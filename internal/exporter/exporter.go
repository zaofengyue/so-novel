package exporter

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zaofengyue/so-novel/internal/model"
	"golang.org/x/text/encoding/simplifiedchinese"
)

var (
	htmlTitleRe = regexp.MustCompile(`<title>(.*?)</title>`)
	htmlTagRe   = regexp.MustCompile(`<[^>]+>`)
	brTagRe     = regexp.MustCompile(`(?i)<br\s*/?>`)
	hrTagRe     = regexp.MustCompile(`(?i)<hr\s*/?>`)
	imgTagRe    = regexp.MustCompile(`(?i)<img[^>]*>`)
)

func Export(ctx context.Context, cfg model.AppConfig, book model.BookInfo, chapterDir string) (string, error) {
	ext := strings.ToLower(strings.TrimSpace(cfg.ExtName))
	switch ext {
	case "txt":
		return exportTXT(cfg, book, chapterDir)
	case "epub":
		return exportEPUB(ctx, cfg, book, chapterDir)
	case "html":
		return exportHTMLZip(book, chapterDir)
	default:
		return "", fmt.Errorf("Go 极简版暂不支持 %s 格式，请选择 epub / txt / html", ext)
	}
}

func sortedChapterFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.Contains(e.Name(), "_") {
			files = append(files, e.Name())
		}
	}
	extractOrder := func(name string) int {
		prefix, _, _ := strings.Cut(name, "_")
		n, err := strconv.Atoi(prefix)
		if err != nil {
			return 1 << 30
		}
		return n
	}
	sort.Slice(files, func(i, j int) bool {
		return extractOrder(files[i]) < extractOrder(files[j])
	})
	return files, nil
}

func exportTXT(cfg model.AppConfig, book model.BookInfo, chapterDir string) (string, error) {
	files, err := sortedChapterFiles(chapterDir)
	if err != nil {
		return "", err
	}
	outName := fmt.Sprintf("%s(%s).txt", book.BookName, book.Author)
	outPath := filepath.Join(cfg.DownloadPath, outName)
	_ = os.Remove(outPath)

	var buf bytes.Buffer
	intro := strings.TrimSpace(htmlTagRe.ReplaceAllString(book.Intro, ""))
	if intro == "" {
		intro = "暂无"
	}
	buf.WriteString(fmt.Sprintf("书名：%s\n作者：%s\n简介：%s\n\n", book.BookName, book.Author, intro))

	for _, name := range files {
		data, err := os.ReadFile(filepath.Join(chapterDir, name))
		if err != nil {
			continue
		}
		buf.Write(data)
		if !bytes.HasSuffix(data, []byte("\n")) {
			buf.WriteByte('\n')
		}
	}

	content := buf.Bytes()
	if strings.EqualFold(strings.TrimSpace(cfg.TxtEncoding), "GBK") {
		encoded, err := simplifiedchinese.GBK.NewEncoder().Bytes(content)
		if err == nil {
			content = encoded
		}
	}

	if err := os.WriteFile(outPath, content, 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

func exportHTMLZip(book model.BookInfo, chapterDir string) (string, error) {
	files, err := sortedChapterFiles(chapterDir)
	if err != nil {
		return "", err
	}
	lines := []string{"文件名\t\t\t\t章节名"}
	for _, name := range files {
		raw, err := os.ReadFile(filepath.Join(chapterDir, name))
		if err != nil {
			continue
		}
		idx, _, _ := strings.Cut(name, "_")
		title := ""
		if m := htmlTitleRe.FindSubmatch(raw); len(m) == 2 {
			title = string(m[1])
		}
		lines = append(lines, fmt.Sprintf("%s_.html\t\t%s", idx, title))
	}
	if err := os.WriteFile(filepath.Join(chapterDir, "0_目录.txt"), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return "", err
	}

	zipPath := chapterDir + ".zip"
	_ = os.Remove(zipPath)
	zf, err := os.Create(zipPath)
	if err != nil {
		return "", err
	}
	defer zf.Close()

	zw := zip.NewWriter(zf)
	defer zw.Close()

	entries, err := os.ReadDir(chapterDir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(chapterDir, e.Name()))
		if err != nil {
			continue
		}
		w, err := zw.Create(e.Name())
		if err != nil {
			return "", err
		}
		if _, err := w.Write(data); err != nil {
			return "", err
		}
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	return zipPath, nil
}

func exportEPUB(ctx context.Context, cfg model.AppConfig, book model.BookInfo, chapterDir string) (string, error) {
	files, err := sortedChapterFiles(chapterDir)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", fmt.Errorf("下载章节数为 0，取消生成 EPUB")
	}

	outName := fmt.Sprintf("%s(%s).epub", book.BookName, book.Author)
	outPath := filepath.Join(cfg.DownloadPath, outName)
	_ = os.Remove(outPath)

	zf, err := os.Create(outPath)
	if err != nil {
		return "", err
	}
	defer zf.Close()

	zw := zip.NewWriter(zf)
	defer zw.Close()

	// 1. mimetype 必须为首个且不压缩的文件
	mw, err := zw.CreateHeader(&zip.FileHeader{
		Name:   "mimetype",
		Method: zip.Store,
	})
	if err != nil {
		return "", err
	}
	if _, err := mw.Write([]byte("application/epub+zip")); err != nil {
		return "", err
	}

	// 2. META-INF/container.xml
	if err := writeZipFile(zw, "META-INF/container.xml", []byte(`<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles>
    <rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/>
  </rootfiles>
</container>`)); err != nil {
		return "", err
	}

	// 3. 尝试下载封面
	var coverBytes []byte
	if strings.HasPrefix(book.CoverURL, "http://") || strings.HasPrefix(book.CoverURL, "https://") {
		coverBytes = fetchBytes(ctx, book.CoverURL)
	}

	type chapterItem struct {
		id    string
		href  string
		title string
	}
	var manifestItems strings.Builder
	var spineItems strings.Builder
	var navPoints strings.Builder

	manifestItems.WriteString(`    <item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/>` + "\n")
	if len(coverBytes) > 0 {
		if err := writeZipFile(zw, "OEBPS/cover.jpg", coverBytes); err != nil {
			return "", err
		}
		manifestItems.WriteString(`    <item id="cover-image" href="cover.jpg" media-type="image/jpeg"/>` + "\n")
		coverHTML := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.1//EN" "http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" lang="zh">
<head><title>封面</title><style>body{margin:0;text-align:center;}img{max-width:100%;max-height:100%;}</style></head>
<body><div><img src="cover.jpg" alt="cover"/></div></body>
</html>`
		if err := writeZipFile(zw, "OEBPS/cover.html", []byte(coverHTML)); err != nil {
			return "", err
		}
		manifestItems.WriteString(`    <item id="cover" href="cover.html" media-type="application/xhtml+xml"/>` + "\n")
		spineItems.WriteString(`    <itemref idref="cover"/>` + "\n")
	}

	digits := len(strconv.Itoa(len(files)))
	playOrder := 1
	if len(coverBytes) > 0 {
		navPoints.WriteString(fmt.Sprintf(`    <navPoint id="nav-cover" playOrder="%d"><navLabel><text>封面</text></navLabel><content src="cover.html"/></navPoint>`+"\n", playOrder))
		playOrder++
	}

	var items []chapterItem
	for i, name := range files {
		raw, err := os.ReadFile(filepath.Join(chapterDir, name))
		if err != nil {
			continue
		}
		base := strings.TrimSuffix(name, filepath.Ext(name))
		_, title, found := strings.Cut(base, "_")
		if !found || title == "" {
			title = fmt.Sprintf("第 %d 章", i+1)
		}
		id := fmt.Sprintf("ch%0*d", digits, i+1)
		href := id + ".xhtml"

		xhtml := wrapChapterXHTML(title, string(raw))
		if err := writeZipFile(zw, "OEBPS/"+href, []byte(xhtml)); err != nil {
			return "", err
		}

		items = append(items, chapterItem{id: id, href: href, title: title})
		manifestItems.WriteString(fmt.Sprintf(`    <item id="%s" href="%s" media-type="application/xhtml+xml"/>`+"\n", id, href))
		spineItems.WriteString(fmt.Sprintf(`    <itemref idref="%s"/>`+"\n", id))
		navPoints.WriteString(fmt.Sprintf(`    <navPoint id="nav-%s" playOrder="%d"><navLabel><text>%s</text></navLabel><content src="%s"/></navPoint>`+"\n",
			id, playOrder, html.EscapeString(title), href))
		playOrder++
	}

	if len(items) == 0 {
		return "", fmt.Errorf("未写入有效章节，取消生成 EPUB")
	}

	bookUUID := fmt.Sprintf("sonovel-%d", time.Now().UnixNano())
	coverMeta := ""
	guideXML := ""
	if len(coverBytes) > 0 {
		coverMeta = `    <meta name="cover" content="cover-image"/>` + "\n"
		guideXML = `  <guide><reference type="cover" title="封面" href="cover.html"/></guide>` + "\n"
	}

	opf := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" unique-identifier="BookId" version="2.0">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf">
    <dc:title>%s</dc:title>
    <dc:creator opf:role="aut">%s</dc:creator>
    <dc:language>zh</dc:language>
    <dc:description>%s</dc:description>
    <dc:publisher>so-novel</dc:publisher>
    <dc:identifier id="BookId">%s</dc:identifier>
%s  </metadata>
  <manifest>
%s  </manifest>
  <spine toc="ncx">
%s  </spine>
%s</package>`,
		html.EscapeString(book.BookName),
		html.EscapeString(book.Author),
		html.EscapeString(strings.TrimSpace(htmlTagRe.ReplaceAllString(book.Intro, ""))),
		bookUUID,
		coverMeta,
		manifestItems.String(),
		spineItems.String(),
		guideXML,
	)

	if err := writeZipFile(zw, "OEBPS/content.opf", []byte(opf)); err != nil {
		return "", err
	}

	ncx := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1">
  <head>
    <meta name="dtb:uid" content="%s"/>
    <meta name="dtb:depth" content="1"/>
  </head>
  <docTitle><text>%s</text></docTitle>
  <navMap>
%s  </navMap>
</ncx>`, bookUUID, html.EscapeString(book.BookName), navPoints.String())

	if err := writeZipFile(zw, "OEBPS/toc.ncx", []byte(ncx)); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}

	return outPath, nil
}

func wrapChapterXHTML(title, rawFragment string) string {
	cleaned := brTagRe.ReplaceAllString(rawFragment, "<br/>")
	cleaned = hrTagRe.ReplaceAllString(cleaned, "<hr/>")
	cleaned = imgTagRe.ReplaceAllStringFunc(cleaned, func(tag string) string {
		if strings.HasSuffix(tag, "/>") {
			return tag
		}
		return strings.TrimSuffix(tag, ">") + "/>"
	})
	cleaned = strings.ReplaceAll(cleaned, "&nbsp;", "&#160;")

	// 若已是完整 html/xhtml 文档则保留 body 内部或直接规范化
	if strings.Contains(cleaned, "<html") {
		if start := strings.Index(cleaned, "<body>"); start >= 0 {
			if end := strings.LastIndex(cleaned, "</body>"); end > start {
				cleaned = cleaned[start+len("<body>") : end]
			}
		}
	}

	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.1//EN" "http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" lang="zh">
<head>
  <title>%s</title>
  <style type="text/css">
    body { line-height: 1.75; margin: 1.2em; }
    h1 { font-size: 1.3em; margin-bottom: 1em; }
    p { text-indent: 2em; margin: 0.6em 0; }
  </style>
</head>
<body>
%s
</body>
</html>`, html.EscapeString(title), cleaned)
}

func writeZipFile(zw *zip.Writer, name string, data []byte) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func fetchBytes(ctx context.Context, targetURL string) []byte {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 5*1024*1024))
	if err != nil {
		return nil
	}
	return data
}
