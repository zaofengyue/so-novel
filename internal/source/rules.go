package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zaofengyue/so-novel/internal/config"
	"github.com/zaofengyue/so-novel/internal/model"
)

const (
	metaBookName         = `meta[property="og:novel:book_name"]`
	metaAuthor           = `meta[property="og:novel:author"]`
	metaIntro            = `meta[name="description"]`
	metaCategory         = `meta[property="og:novel:category"]`
	metaCoverURL         = `meta[property="og:image"]`
	metaLatestChapter    = `meta[property="og:novel:latest_chapter_name"]`
	metaLatestChapterURL = `meta[property="og:novel:latest_chapter_url"]`
	metaLastUpdateTime   = `meta[property="og:novel:update_time"]`
	metaStatus           = `meta[property="og:novel:status"]`
)

type Store struct {
	mu          sync.RWMutex
	cfgMgr      *config.Manager
	cachedRules []model.Rule
	cachedFile  string
}

func NewStore(cfgMgr *config.Manager) *Store {
	return &Store{cfgMgr: cfgMgr}
}

func resolveRulesDir() string {
	for _, dir := range []string{"rules", filepath.Join("bundle", "rules")} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return "rules"
}

func (s *Store) Reload() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cachedRules = nil
	s.cachedFile = ""
}

func (s *Store) ListRuleFiles() []string {
	dir := resolveRulesDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{}
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			files = append(files, e.Name())
		}
	}
	sort.Slice(files, func(i, j int) bool {
		if files[i] == "main.json" {
			return true
		}
		if files[j] == "main.json" {
			return false
		}
		return strings.ToLower(files[i]) < strings.ToLower(files[j])
	})
	return files
}

func (s *Store) GetActivatedRules() ([]model.Rule, error) {
	cfg := s.cfgMgr.Snapshot()
	activeFile := cfg.ActiveRules
	if activeFile == "" {
		activeFile = "main.json"
	}

	s.mu.RLock()
	if s.cachedRules != nil && s.cachedFile == activeFile {
		cp := cloneRules(s.cachedRules)
		s.mu.RUnlock()
		return cp, nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cachedRules != nil && s.cachedFile == activeFile {
		return cloneRules(s.cachedRules), nil
	}

	path := activeFile
	if !filepath.IsAbs(path) {
		path = filepath.Join(resolveRulesDir(), activeFile)
	}
	rules, err := loadRulesFromFile(path)
	if err != nil {
		return nil, err
	}
	s.cachedRules = rules
	s.cachedFile = activeFile
	return cloneRules(rules), nil
}

func loadRulesFromFile(path string) ([]model.Rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("书源规则文件不存在或不可读 (%s): %w", path, err)
	}
	var rules []model.Rule
	if err := json.Unmarshal(data, &rules); err != nil {
		return nil, fmt.Errorf("解析书源规则失败 (%s): %w", path, err)
	}
	for i := range rules {
		rules[i].ID = i + 1
		applyDefaultRule(&rules[i])
	}
	return rules, nil
}

func applyDefaultRule(r *model.Rule) {
	if strings.TrimSpace(r.Language) == "" {
		r.Language = "zh-CN"
	}
	if r.Search != nil {
		if strings.TrimSpace(r.Search.BaseURI) == "" {
			r.Search.BaseURI = r.URL
		}
		if r.Search.Timeout <= 0 {
			r.Search.Timeout = 15
		}
	}
	if r.Book == nil {
		r.Book = &model.BookRule{}
	}
	if strings.TrimSpace(r.Book.BaseURI) == "" {
		r.Book.BaseURI = r.URL
	}
	if r.Book.Timeout <= 0 {
		r.Book.Timeout = 15
	}
	if r.Book.BookName == "" {
		r.Book.BookName = metaBookName
	}
	if r.Book.Author == "" {
		r.Book.Author = metaAuthor
	}
	if r.Book.Intro == "" {
		r.Book.Intro = metaIntro
	}
	if r.Book.CoverURL == "" {
		r.Book.CoverURL = metaCoverURL
	}
	if r.Book.Category == "" {
		r.Book.Category = metaCategory
	}
	if r.Book.LatestChapter == "" {
		r.Book.LatestChapter = metaLatestChapter
	}
	if r.Book.LatestChapterURL == "" {
		r.Book.LatestChapterURL = metaLatestChapterURL
	}
	if r.Book.LastUpdateTime == "" {
		r.Book.LastUpdateTime = metaLastUpdateTime
	}
	if r.Book.Status == "" {
		r.Book.Status = metaStatus
	}

	if r.Toc != nil {
		if strings.TrimSpace(r.Toc.BaseURI) == "" {
			r.Toc.BaseURI = r.URL
		}
		if r.Toc.Timeout <= 0 {
			r.Toc.Timeout = 60
		}
	}
	if r.Chapter != nil {
		if strings.TrimSpace(r.Chapter.BaseURI) == "" {
			r.Chapter.BaseURI = r.URL
		}
		if r.Chapter.Timeout <= 0 {
			r.Chapter.Timeout = 15
		}
	}
}

func cloneRules(src []model.Rule) []model.Rule {
	out := make([]model.Rule, len(src))
	for i, r := range src {
		cp := r
		if r.Search != nil {
			sr := *r.Search
			cp.Search = &sr
		}
		if r.Book != nil {
			br := *r.Book
			cp.Book = &br
		}
		if r.Toc != nil {
			tr := *r.Toc
			cp.Toc = &tr
		}
		if r.Chapter != nil {
			cr := *r.Chapter
			cp.Chapter = &cr
		}
		if r.Crawl != nil {
			cw := *r.Crawl
			cp.Crawl = &cw
		}
		out[i] = cp
	}
	return out
}

func (s *Store) GetRuleByURL(bookURL string) (model.Rule, error) {
	rules, err := s.GetActivatedRules()
	if err != nil {
		return model.Rule{}, err
	}
	for _, r := range rules {
		if strings.HasPrefix(bookURL, r.URL) {
			return r, nil
		}
	}
	return model.Rule{}, fmt.Errorf("%s 中找不到匹配 %s 的书源规则", s.cfgMgr.Snapshot().ActiveRules, bookURL)
}

func (s *Store) GetRuleByID(id int) (model.Rule, error) {
	rules, err := s.GetActivatedRules()
	if err != nil {
		return model.Rule{}, err
	}
	for _, r := range rules {
		if r.ID == id {
			return r, nil
		}
	}
	return model.Rule{}, fmt.Errorf("%s 中找不到 ID 为 %d 的书源规则", s.cfgMgr.Snapshot().ActiveRules, id)
}

func (s *Store) GetSearchableRules() ([]model.Rule, error) {
	rules, err := s.GetActivatedRules()
	if err != nil {
		return nil, err
	}
	var res []model.Rule
	for _, r := range rules {
		if !r.Disabled && r.Search != nil && !r.Search.Disabled {
			res = append(res, r)
		}
	}
	return res, nil
}

func (s *Store) GetActivatedSources() ([]model.SourceInfo, error) {
	rules, err := s.GetActivatedRules()
	if err != nil {
		return nil, err
	}
	out := make([]model.SourceInfo, 0, len(rules))
	for _, r := range rules {
		out = append(out, model.SourceInfo{
			ID:              r.ID,
			Name:            r.Name,
			URL:             r.URL,
			Comment:         r.Comment,
			NeedProxy:       r.NeedProxy,
			Disabled:        r.Disabled,
			SearchSupported: r.Search != nil && !r.Search.Disabled,
		})
	}
	return out, nil
}

func (s *Store) CheckAvailability(clientSelector func(model.Rule) *http.Client) ([]model.SourceInfo, error) {
	rules, err := s.GetActivatedRules()
	if err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return []model.SourceInfo{}, nil
	}

	results := make([]model.SourceInfo, len(rules))
	var wg sync.WaitGroup
	for i, rule := range rules {
		wg.Add(1)
		go func(idx int, r model.Rule) {
			defer wg.Done()
			info := model.SourceInfo{
				ID:              r.ID,
				Name:            r.Name,
				URL:             r.URL,
				Comment:         r.Comment,
				NeedProxy:       r.NeedProxy,
				Disabled:        r.Disabled,
				SearchSupported: r.Search != nil && !r.Search.Disabled,
			}
			client := clientSelector(r)
			req, err := http.NewRequest(http.MethodHead, r.URL, nil)
			if err != nil {
				d, c := -1, -1
				info.Delay, info.Code = &d, &c
				results[idx] = info
				return
			}
			req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

			subClient := *client
			subClient.Timeout = 4 * time.Second
			start := time.Now()
			resp, err := subClient.Do(req)
			if err != nil {
				d, c := -1, -1
				info.Delay, info.Code = &d, &c
				results[idx] = info
				return
			}
			_ = resp.Body.Close()
			d := int(time.Since(start).Milliseconds())
			c := resp.StatusCode
			info.Delay, info.Code = &d, &c
			results[idx] = info
		}(i, rule)
	}
	wg.Wait()

	sort.Slice(results, func(i, j int) bool {
		di := 1 << 30
		if results[i].Delay != nil && *results[i].Delay >= 0 {
			di = *results[i].Delay
		}
		dj := 1 << 30
		if results[j].Delay != nil && *results[j].Delay >= 0 {
			dj = *results[j].Delay
		}
		return di < dj
	})
	return results, nil
}

var ErrSourceDisabled = errors.New("书源已被禁用")
