package crawler

import (
	"context"
	"fmt"
	stdhtml "html"
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/zaofengyue/so-novel/internal/dsl"
	"github.com/zaofengyue/so-novel/internal/model"
	"golang.org/x/net/html"
)

var (
	bookIDTimeRe      = regexp.MustCompile(`(更新时间|最后更新)：`)
	multiPageSuffixRe = regexp.MustCompile(`.*[-_]\d\.html$`)
	genericEndTextRe  = regexp.MustCompile(`(下一章|没有了|>>|书末页)`)
	whitespaceCleanRe = regexp.MustCompile(`\s+`)
)

func ApplyRuleCrawlSettings(cfg *model.AppConfig, rule model.Rule) {
	if rule.Crawl == nil {
		return
	}
	if rule.Crawl.Concurrency != nil {
		cfg.Concurrency = *rule.Crawl.Concurrency
	}
	if rule.Crawl.MinInterval != nil {
		cfg.MinInterval = *rule.Crawl.MinInterval
	}
	if rule.Crawl.MaxInterval != nil {
		cfg.MaxInterval = *rule.Crawl.MaxInterval
	}
	if rule.Crawl.MaxAttempts != nil {
		cfg.MaxRetries = *rule.Crawl.MaxAttempts
	}
	if rule.Crawl.RetryMinInterval != nil {
		cfg.RetryMinInterval = *rule.Crawl.RetryMinInterval
	}
	if rule.Crawl.RetryMaxInterval != nil {
		cfg.RetryMaxInterval = *rule.Crawl.RetryMaxInterval
	}
}

func SearchSingle(ctx context.Context, cfg model.AppConfig, router *HttpRouter, rule model.Rule, keyword string) ([]model.SearchResult, error) {
	if rule.Disabled || rule.Search == nil || rule.Search.Disabled {
		return nil, nil
	}
	ApplyRuleCrawlSettings(&cfg, rule)
	r := rule.Search
	client := router.Select(rule)

	searchURL, err := processSearchURL(r.URL, keyword)
	if err != nil {
		return nil, err
	}

	var rawBody, finalURL string
	if strings.EqualFold(r.Method, http.MethodPost) {
		form := buildFormBody(r.Data, keyword)
		rawBody, finalURL, err = DoRequest(ctx, client, http.MethodPost, searchURL, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded", r.Cookies, r.Timeout)
	} else {
		rawBody, finalURL, err = DoRequest(ctx, client, http.MethodGet, searchURL, nil, "", r.Cookies, r.Timeout)
	}
	if err != nil {
		return nil, err
	}

	processedBody, err := processSearchResultJS(rawBody, r.Result)
	if err != nil {
		return nil, err
	}
	if HasCF(processedBody) {
		cfHTML, cfErr := BypassCF(ctx, cfg, searchURL)
		if cfErr != nil {
			return nil, cfErr
		}
		processedBody = cfHTML
	}

	doc, err := ParseHTML(processedBody)
	if err != nil {
		return nil, err
	}

	results := extractSearchResults(ctx, cfg, client, rule, doc, finalURL)
	if r.NextPage == "" || len(results) == 0 {
		return results, nil
	}

	nextEls := SelectNodes(doc, r.NextPage)
	if len(nextEls) == 0 {
		return results, nil
	}

	seen := make(map[string]bool)
	var pageURLs []string
	for _, el := range nextEls {
		href := resolveAttr(el, "href", r.BaseURI, true)
		if href != "" && !seen[href] {
			seen[href] = true
			pageURLs = append(pageURLs, href)
		}
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, u := range pageURLs {
		wg.Add(1)
		go func(pageURL string) {
			defer wg.Done()
			pageBody, pageFinal, err := DoRequest(ctx, client, http.MethodGet, pageURL, nil, "", r.Cookies, r.Timeout)
			if err != nil {
				return
			}
			pageBody, err = processSearchResultJS(pageBody, r.Result)
			if err != nil {
				return
			}
			pageDoc, err := ParseHTML(pageBody)
			if err != nil {
				return
			}
			extra := extractSearchResults(ctx, cfg, client, rule, pageDoc, pageFinal)
			mu.Lock()
			results = append(results, extra...)
			mu.Unlock()
		}(u)
	}
	wg.Wait()

	if cfg.SearchLimit > 0 && len(results) > cfg.SearchLimit {
		results = results[:cfg.SearchLimit]
	}
	return results, nil
}

func AggregatedSearch(ctx context.Context, cfg model.AppConfig, router *HttpRouter, rules []model.Rule, keyword string) []model.SearchResult {
	var mu sync.Mutex
	var all []model.SearchResult
	var wg sync.WaitGroup

	for _, rule := range rules {
		if rule.Disabled || rule.Search == nil || rule.Search.Disabled {
			continue
		}
		wg.Add(1)
		go func(r model.Rule) {
			defer wg.Done()
			res, err := SearchSingle(ctx, cfg, router, r, keyword)
			if err != nil || len(res) == 0 {
				return
			}
			mu.Lock()
			all = append(all, res...)
			mu.Unlock()
		}(rule)
	}
	wg.Wait()

	return FilterAndSortSearch(all, keyword, cfg.SearchFilter == 1)
}

func FilterAndSortSearch(list []model.SearchResult, kw string, enableFilter bool) []model.SearchResult {
	kw = strings.TrimSpace(kw)
	if len(list) == 0 || kw == "" {
		return list
	}

	type scored struct {
		item model.SearchResult
		sim  float64
	}
	bookSims := make([]float64, len(list))
	authorSims := make([]float64, len(list))
	var bookWeight, authorWeight float64
	for i, sr := range list {
		bs := textSimilarity(kw, sr.BookName)
		as := textSimilarity(kw, sr.Author)
		bookSims[i] = bs
		authorSims[i] = as
		bookWeight += bs
		authorWeight += as
	}
	isAuthor := bookWeight < authorWeight

	var items []scored
	for i, sr := range list {
		sim := bookSims[i]
		if isAuthor {
			sim = authorSims[i]
		}
		if enableFilter && sim <= 0.25 {
			continue
		}
		if !enableFilter && sim <= 0 {
			continue
		}
		items = append(items, scored{item: sr, sim: sim})
	}
	if len(items) == 0 {
		for i, sr := range list {
			sim := bookSims[i]
			if isAuthor {
				sim = authorSims[i]
			}
			if sim > 0 {
				items = append(items, scored{item: sr, sim: sim})
			}
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].sim != items[j].sim {
			return items[i].sim > items[j].sim
		}
		return items[i].item.BookName < items[j].item.BookName
	})

	out := make([]model.SearchResult, len(items))
	for i, it := range items {
		out[i] = it.item
	}
	return out
}

func textSimilarity(a, b string) float64 {
	ra := []rune(strings.ToLower(strings.TrimSpace(a)))
	rb := []rune(strings.ToLower(strings.TrimSpace(b)))
	if len(ra) == 0 || len(rb) == 0 {
		return 0
	}
	if string(ra) == string(rb) {
		return 1.0
	}
	dist := levenshtein(ra, rb)
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	sim := 1.0 - float64(dist)/float64(maxLen)
	if strings.Contains(string(rb), string(ra)) && sim < 0.7 {
		sim = 0.7
	}
	return sim
}

func levenshtein(a, b []rune) int {
	dp := make([]int, len(b)+1)
	for j := 0; j <= len(b); j++ {
		dp[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := dp[0]
		dp[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			tmp := dp[j]
			minVal := dp[j] + 1
			if dp[j-1]+1 < minVal {
				minVal = dp[j-1] + 1
			}
			if prev+cost < minVal {
				minVal = prev + cost
			}
			dp[j] = minVal
			prev = tmp
		}
	}
	return dp[len(b)]
}

func extractSearchResults(ctx context.Context, cfg model.AppConfig, client *http.Client, rule model.Rule, doc *html.Node, finalURL string) []model.SearchResult {
	r := rule.Search
	selector := strings.TrimSpace(strings.Split(r.Result, "@js:")[0])
	els := SelectNodes(doc, selector)

	// 若直接跳转到了详情页
	if len(els) == 0 && rule.Book != nil && len(SelectNodes(doc, rule.Book.BookName)) > 0 && finalURL != "" {
		book, err := ParseBook(ctx, cfg, client, rule, finalURL)
		if err != nil || strings.TrimSpace(book.BookName) == "" {
			return nil
		}
		return []model.SearchResult{{
			SourceID:       rule.ID,
			SourceName:     rule.Name,
			URL:            finalURL,
			BookName:       book.BookName,
			Author:         book.Author,
			LatestChapter:  book.LatestChapter,
			LastUpdateTime: book.LastUpdateTime,
		}}
	}

	var list []model.SearchResult
	limit := len(els)
	if cfg.SearchLimit > 0 && cfg.SearchLimit < limit {
		limit = cfg.SearchLimit
	}
	for _, el := range els {
		bookName := strings.TrimSpace(Extract(el, r.BookName, r.BaseURI))
		if bookName == "" {
			continue
		}
		href := ExtractWithType(el, r.BookName, ContentAttrHref, r.BaseURI)
		if href == "" {
			continue
		}
		list = append(list, model.SearchResult{
			SourceID:       rule.ID,
			SourceName:     rule.Name,
			URL:            href,
			BookName:       bookName,
			Author:         strings.TrimSpace(Extract(el, r.Author, r.BaseURI)),
			Category:       strings.TrimSpace(Extract(el, r.Category, r.BaseURI)),
			LatestChapter:  strings.TrimSpace(Extract(el, r.LatestChapter, r.BaseURI)),
			LastUpdateTime: strings.TrimSpace(Extract(el, r.LastUpdateTime, r.BaseURI)),
			Status:         strings.TrimSpace(Extract(el, r.Status, r.BaseURI)),
			WordCount:      strings.TrimSpace(Extract(el, r.WordCount, r.BaseURI)),
		})
		if len(list) >= limit {
			break
		}
	}
	return list
}

func ParseBook(ctx context.Context, cfg model.AppConfig, client *http.Client, rule model.Rule, bookURL string) (model.BookInfo, error) {
	r := rule.Book
	body, _, err := DoRequest(ctx, client, http.MethodGet, bookURL, nil, "", "", r.Timeout)
	if err != nil {
		return model.BookInfo{}, err
	}
	if HasCF(body) {
		cfHTML, err := BypassCF(ctx, cfg, bookURL)
		if err != nil {
			return model.BookInfo{}, err
		}
		body = cfHTML
	}
	doc, err := ParseHTML(body)
	if err != nil {
		return model.BookInfo{}, err
	}

	bookName := strings.TrimSpace(Extract(doc, r.BookName, r.BaseURI))
	author := strings.TrimSpace(strings.ReplaceAll(Extract(doc, r.Author, r.BaseURI), "作者：", ""))
	if bookName == "" || author == "" {
		return model.BookInfo{}, fmt.Errorf("详情页书名或作者解析为空: %s", bookURL)
	}

	intro := whitespaceCleanRe.ReplaceAllString(Extract(doc, r.Intro, r.BaseURI), " ")
	cover := Extract(doc, r.CoverURL, r.BaseURI)
	if cover == "" {
		cover = ExtractWithType(doc, r.CoverURL, ContentAttrSrc, r.BaseURI)
	}

	return model.BookInfo{
		URL:            bookURL,
		BookName:       bookName,
		Author:         author,
		Intro:          strings.TrimSpace(intro),
		Category:       strings.TrimSpace(Extract(doc, r.Category, r.BaseURI)),
		CoverURL:       cover,
		LatestChapter:  strings.TrimSpace(Extract(doc, r.LatestChapter, r.BaseURI)),
		LastUpdateTime: strings.TrimSpace(bookIDTimeRe.ReplaceAllString(Extract(doc, r.LastUpdateTime, r.BaseURI), "")),
		Status:         strings.TrimSpace(Extract(doc, r.Status, r.BaseURI)),
	}, nil
}

func ParseToc(ctx context.Context, cfg model.AppConfig, client *http.Client, rule model.Rule, bookURL string) ([]model.Chapter, error) {
	if rule.Toc == nil {
		return nil, fmt.Errorf("书源未配置 toc 目录规则")
	}
	rToc := rule.Toc
	rBook := rule.Book

	baseURI := rToc.BaseURI
	tocURL := bookURL

	if rBook != nil && strings.TrimSpace(rBook.URL) != "" {
		pattern := strings.Split(rBook.URL, "@js:")[0]
		if re, err := regexp.Compile(pattern); err == nil {
			if m := re.FindStringSubmatch(bookURL); len(m) > 1 {
				id := m[1]
				if strings.Contains(baseURI, "%s") {
					baseURI = strings.Replace(baseURI, "%s", id, 1)
				}
				if strings.Contains(rToc.URL, "%s") {
					tocURL = strings.Replace(rToc.URL, "%s", id, 1)
				}
			}
		}
	}

	urls := []string{tocURL}
	seen := map[string]bool{tocURL: true}

	if strings.TrimSpace(rToc.NextPage) != "" {
		body, _, err := DoRequest(ctx, client, http.MethodGet, tocURL, nil, "", "", rBook.Timeout)
		if err != nil {
			return nil, err
		}
		if HasCF(body) {
			if cfHTML, cfErr := BypassCF(ctx, cfg, tocURL); cfErr == nil {
				body = cfHTML
			}
		}
		doc, err := ParseHTML(body)
		if err == nil {
			els := SelectNodes(doc, rToc.NextPage)
			if len(els) > 0 {
				var optionURLs []string
				hasOptAttr := false
				for _, el := range els {
					if v := resolveAttr(el, "value", baseURI, false); v != "" {
						hasOptAttr = true
						break
					}
				}
				if hasOptAttr {
					for _, el := range els {
						u := resolveAttr(el, "href", baseURI, true)
						if u == "" {
							u = resolveAttr(el, "value", baseURI, true)
						}
						if u != "" {
							optionURLs = append(optionURLs, u)
						}
					}
					if len(optionURLs) > 0 {
						urls = deduplicateOrdered(append(urls, optionURLs...))
					}
				} else {
					curDoc := doc
					for {
						nextHref := ExtractWithType(curDoc, rToc.NextPage, ContentAttrHref, baseURI)
						if nextHref == "" {
							nextHref = ExtractWithType(curDoc, rToc.NextPage, ContentAttrValue, baseURI)
						}
						if nextHref == "" || (!strings.HasPrefix(nextHref, "http://") && !strings.HasPrefix(nextHref, "https://")) || seen[nextHref] {
							break
						}
						seen[nextHref] = true
						urls = append(urls, nextHref)
						nextBody, _, err := DoRequest(ctx, client, http.MethodGet, nextHref, nil, "", "", rToc.Timeout)
						if err != nil {
							break
						}
						curDoc, err = ParseHTML(nextBody)
						if err != nil {
							break
						}
					}
				}
			}
		}
	}

	pageNodes := make([][]*html.Node, len(urls))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 5)

	for i, pageURL := range urls {
		wg.Add(1)
		go func(idx int, u string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			body, _, err := DoRequest(ctx, client, http.MethodGet, u, nil, "", "", rToc.Timeout)
			if err != nil {
				return
			}
			if HasCF(body) {
				if cfHTML, cfErr := BypassCF(ctx, cfg, u); cfErr == nil {
					body = cfHTML
				}
			}
			doc, err := ParseHTML(body)
			if err != nil {
				return
			}
			if strings.TrimSpace(rToc.List) != "" {
				listHTML := ExtractWithType(doc, rToc.List, ContentHTML, baseURI)
				if listDoc, err := ParseHTML(listHTML); err == nil {
					pageNodes[idx] = SelectNodes(listDoc, rToc.Item)
					return
				}
			}
			pageNodes[idx] = SelectNodes(doc, rToc.Item)
		}(i, pageURL)
	}
	wg.Wait()

	var chapters []model.Chapter
	seenChapter := make(map[string]bool)
	order := 1
	for _, nodes := range pageNodes {
		if len(nodes) == 0 {
			continue
		}
		if rToc.IsDesc {
			for j := len(nodes) - 1; j >= 0; j-- {
				ch := buildChapter(nodes[j], rToc, baseURI, order)
				if ch.URL != "" && !seenChapter[ch.URL] {
					seenChapter[ch.URL] = true
					chapters = append(chapters, ch)
					order++
				}
			}
		} else {
			for j := 0; j < len(nodes); j++ {
				ch := buildChapter(nodes[j], rToc, baseURI, order)
				if ch.URL != "" && !seenChapter[ch.URL] {
					seenChapter[ch.URL] = true
					chapters = append(chapters, ch)
					order++
				}
			}
		}
	}
	return chapters, nil
}

func buildChapter(node *html.Node, r *model.TocRule, baseURI string, order int) model.Chapter {
	title := strings.TrimSpace(goquery.NewDocumentFromNode(node).Text())
	chURL := resolveAttr(node, "href", baseURI, true)
	return model.Chapter{
		Order: order,
		Title: title,
		URL:   chURL,
	}
}

func FetchChapter(ctx context.Context, cfg model.AppConfig, client *http.Client, rule model.Rule, ch model.Chapter) (model.Chapter, error) {
	if rule.Chapter == nil {
		return ch, fmt.Errorf("书源未配置 chapter 规则")
	}
	r := rule.Chapter

	fetchOnce := func(delay time.Duration) (string, error) {
		if delay > 0 {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(delay):
			}
		}
		if strings.TrimSpace(r.NextPage) == "" {
			return fetchSingleChapterPage(ctx, cfg, client, ch.URL, r)
		}
		return fetchPaginatedChapter(ctx, cfg, client, ch.URL, delay, r)
	}

	rawContent, err := fetchOnce(randomDuration(cfg.MinInterval, cfg.MaxInterval))
	if err != nil {
		if cfg.EnableRetry == 0 {
			return ch, err
		}
		var lastErr = err
		for attempt := 1; attempt <= cfg.MaxRetries; attempt++ {
			if ctx.Err() != nil {
				return ch, ctx.Err()
			}
			wait := randomDuration(cfg.RetryMinInterval, cfg.RetryMaxInterval) * time.Duration(attempt)
			rawContent, lastErr = fetchOnce(wait)
			if lastErr == nil {
				break
			}
		}
		if lastErr != nil {
			return ch, lastErr
		}
	}

	ch.Content = formatChapterContent(cfg.ExtName, ch.Title, rawContent, r)
	return ch, nil
}

func fetchSingleChapterPage(ctx context.Context, cfg model.AppConfig, client *http.Client, chapterURL string, r *model.ChapterRule) (string, error) {
	body, _, err := DoRequest(ctx, client, http.MethodGet, chapterURL, nil, "", "", r.Timeout)
	if err != nil {
		return "", err
	}
	if HasCF(body) {
		cfHTML, err := BypassCF(ctx, cfg, chapterURL)
		if err != nil {
			return "", err
		}
		body = cfHTML
	}
	doc, err := ParseHTML(body)
	if err != nil {
		return "", err
	}
	content := ExtractWithType(doc, r.Content, ContentHTML, r.BaseURI)
	if strings.TrimSpace(content) == "" {
		return "", fmt.Errorf("正文内容为空 (%s)", chapterURL)
	}
	return content, nil
}

func fetchPaginatedChapter(ctx context.Context, cfg model.AppConfig, client *http.Client, startURL string, interval time.Duration, r *model.ChapterRule) (string, error) {
	var builder strings.Builder
	nextURL := startURL
	seen := map[string]bool{}

	for page := 0; page < 50; page++ {
		if seen[nextURL] {
			break
		}
		seen[nextURL] = true

		body, _, err := DoRequest(ctx, client, http.MethodGet, nextURL, nil, "", "", r.Timeout)
		if err != nil {
			return "", err
		}
		if HasCF(body) {
			cfHTML, err := BypassCF(ctx, cfg, nextURL)
			if err != nil {
				return "", err
			}
			body = cfHTML
		}
		doc, err := ParseHTML(body)
		if err != nil {
			return "", err
		}

		content := ExtractWithType(doc, r.Content, ContentHTML, r.BaseURI)
		if strings.TrimSpace(content) == "" {
			return "", fmt.Errorf("分页正文为空 (%s)", nextURL)
		}
		builder.WriteString(content)

		nextEls := SelectNodes(doc, r.NextPage)
		candidate := ""
		if strings.TrimSpace(r.NextPageInJs) != "" {
			candidate = strings.TrimSpace(ExtractWithType(doc, r.NextPageInJs, ContentHTML, r.BaseURI))
		} else if len(nextEls) > 0 {
			candidate = resolveAttr(nextEls[0], "href", r.BaseURI, true)
		}

		if candidate == "" || candidate == "END" || isLastChapterPage(candidate, nextEls, r) {
			break
		}
		nextURL = candidate
		if interval > 0 {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(interval):
			}
		}
	}
	return builder.String(), nil
}

func isLastChapterPage(nextURL string, nextEls []*html.Node, r *model.ChapterRule) bool {
	if r.NextChapterLink != "" {
		if re, err := regexp.Compile(r.NextChapterLink); err == nil && re.MatchString(nextURL) {
			return true
		}
	}
	var text strings.Builder
	for _, n := range nextEls {
		text.WriteString(goquery.NewDocumentFromNode(n).Text())
	}
	if !multiPageSuffixRe.MatchString(nextURL) && genericEndTextRe.MatchString(text.String()) {
		return true
	}
	return false
}

func formatChapterContent(extName, title, rawHTML string, r *model.ChapterRule) string {
	gdoc, err := goquery.NewDocumentFromReader(strings.NewReader("<body>" + rawHTML + "</body>"))
	if err == nil && strings.TrimSpace(r.FilterTag) != "" {
		gdoc.Find(r.FilterTag).Remove()
	}

	var paragraphs []string
	if r.ParagraphTagClosed {
		if gdoc != nil {
			gdoc.Find("p").Each(func(_ int, s *goquery.Selection) {
				txt := cleanChapterText(s.Text(), r.FilterTxt)
				if txt != "" {
					paragraphs = append(paragraphs, txt)
				}
			})
		}
	}
	if len(paragraphs) == 0 {
		bodyHTML := rawHTML
		if gdoc != nil {
			if h, err := gdoc.Find("body").Html(); err == nil {
				bodyHTML = h
			}
		}
		sep := `<br\s*/?>+`
		if strings.TrimSpace(r.ParagraphTag) != "" {
			sep = strings.ReplaceAll(r.ParagraphTag, "<br>", `<br\s*/?>`)
		}
		var parts []string
		if re, err := regexp.Compile("(?i)" + sep); err == nil {
			parts = re.Split(bodyHTML, -1)
		} else {
			parts = strings.Split(bodyHTML, "\n")
		}
		tagStripRe := regexp.MustCompile(`<[^>]+>`)
		for _, p := range parts {
			plain := stdhtml.UnescapeString(tagStripRe.ReplaceAllString(p, ""))
			txt := cleanChapterText(plain, r.FilterTxt)
			if txt != "" {
				paragraphs = append(paragraphs, txt)
			}
		}
	}

	if strings.EqualFold(extName, "txt") {
		var out strings.Builder
		out.WriteString(title)
		out.WriteString("\n\n")
		for _, p := range paragraphs {
			out.WriteString("    ")
			out.WriteString(p)
			out.WriteString("\n\n")
		}
		return out.String()
	}

	var out strings.Builder
	out.WriteString("<h1>")
	out.WriteString(stdhtml.EscapeString(title))
	out.WriteString("</h1>\n")
	for _, p := range paragraphs {
		out.WriteString("<p>")
		out.WriteString(stdhtml.EscapeString(p))
		out.WriteString("</p>\n")
	}
	if strings.EqualFold(extName, "html") {
		return fmt.Sprintf("<!DOCTYPE html><html lang=\"zh\"><head><meta charset=\"UTF-8\"><title>%s</title></head><body>\n%s</body></html>",
			stdhtml.EscapeString(title), out.String())
	}
	return out.String()
}

func cleanChapterText(s, filterTxt string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\u200B' || r == '\uFEFF' || (unicode.IsControl(r) && r != '\n' && r != '\t') {
			return -1
		}
		return r
	}, s)
	if strings.TrimSpace(filterTxt) != "" {
		if re, err := regexp.Compile(filterTxt); err == nil {
			s = re.ReplaceAllString(s, "")
		}
	}
	return strings.TrimSpace(s)
}

func processSearchURL(rawURL, keyword string) (string, error) {
	if strings.Contains(rawURL, "@js:") {
		return dsl.Run(rawURL, keyword, true)
	}
	if strings.Contains(rawURL, "%s") {
		return strings.Replace(rawURL, "%s", url.QueryEscape(keyword), 1), nil
	}
	return rawURL, nil
}

func processSearchResultJS(body, resultRule string) (string, error) {
	if strings.Contains(resultRule, "@js:") {
		return dsl.Run(resultRule, body, true)
	}
	return body, nil
}

func buildFormBody(jsonLike, keyword string) url.Values {
	vals := url.Values{}
	trimmed := strings.TrimSpace(jsonLike)
	trimmed = strings.TrimPrefix(trimmed, "{")
	trimmed = strings.TrimSuffix(trimmed, "}")
	if strings.TrimSpace(trimmed) == "" {
		return vals
	}
	for _, pair := range strings.Split(trimmed, ",") {
		k, v, ok := strings.Cut(pair, ":")
		if !ok {
			continue
		}
		key := strings.Trim(strings.TrimSpace(k), `"'`)
		val := strings.Trim(strings.TrimSpace(v), `"'`)
		if val == "%s" {
			val = keyword
		}
		vals.Add(key, val)
	}
	return vals
}

func deduplicateOrdered(in []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func randomDuration(minMs, maxMs int) time.Duration {
	if minMs <= 0 && maxMs <= 0 {
		return 0
	}
	if maxMs <= minMs {
		return time.Duration(minMs) * time.Millisecond
	}
	delta := rand.Intn(maxMs - minMs)
	return time.Duration(minMs+delta) * time.Millisecond
}
