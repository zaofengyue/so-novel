package crawler

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zaofengyue/so-novel/internal/exporter"
	"github.com/zaofengyue/so-novel/internal/model"
)

type ProgressFunc func(current int64, total int)

func SanitizeFileName(name string) string {
	if runtime.GOOS == "windows" {
		replacer := strings.NewReplacer(
			":", "：",
			"*", "＊",
			"?", "？",
			"\"", "'",
			"<", "＜",
			">", "＞",
			"/", "_",
			"\\", "_",
			"|", "_",
		)
		return replacer.Replace(name)
	}
	replacer := strings.NewReplacer(
		".", "。",
		":", "：",
		"/", "／",
		"\x00", "_",
	)
	return replacer.Replace(name)
}

func CrawlBook(ctx context.Context, cfg model.AppConfig, rule model.Rule, bookURL string, startChapter, endChapter *int, onBook func(model.BookInfo), onProgress ProgressFunc) (model.BookInfo, float64, error) {
	ApplyRuleCrawlSettings(&cfg, rule)
	router := NewHttpRouter(cfg)
	client := router.Select(rule)

	toc, err := ParseToc(ctx, cfg, client, rule, bookURL)
	if err != nil {
		return model.BookInfo{}, 0, err
	}
	if len(toc) == 0 {
		return model.BookInfo{}, 0, fmt.Errorf("源站章节目录为空，中止下载")
	}

	if startChapter != nil || endChapter != nil {
		start := 1
		if startChapter != nil && *startChapter > 1 {
			start = *startChapter
		}
		end := len(toc)
		if endChapter != nil && *endChapter < end {
			end = *endChapter
		}
		if start > end || start > len(toc) {
			return model.BookInfo{}, 0, fmt.Errorf("章节范围无效: %d~%d，本书共 %d 章", start, end, len(toc))
		}
		toc = toc[start-1 : end]
	}

	book, err := ParseBook(ctx, cfg, client, rule, bookURL)
	if err != nil {
		return model.BookInfo{}, 0, err
	}
	book.BookName = SanitizeFileName(book.BookName)
	book.Author = SanitizeFileName(book.Author)
	if onBook != nil {
		onBook(book)
	}

	dirName := SanitizeFileName(fmt.Sprintf("%s (%s) %s", book.BookName, book.Author, strings.ToUpper(cfg.ExtName)))
	saveDir := filepath.Join(cfg.DownloadPath, dirName)
	if err := os.MkdirAll(saveDir, 0o755); err != nil {
		return book, 0, fmt.Errorf("创建下载目录失败: %w", err)
	}

	maxConc := cfg.Concurrency
	if maxConc <= 0 {
		maxConc = 20
	}
	if maxConc > 100 {
		maxConc = 100
	}
	if maxConc > len(toc) {
		maxConc = len(toc)
	}

	if onProgress != nil {
		onProgress(0, len(toc))
	}

	startTime := time.Now()
	digits := len(strconv.Itoa(len(toc)))
	notifyStep := len(toc) / 20
	if notifyStep < 1 {
		notifyStep = 1
	} else if notifyStep > 10 {
		notifyStep = 10
	}

	var completed atomic.Int64
	sem := make(chan struct{}, maxConc)
	var wg sync.WaitGroup

	for _, ch := range toc {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(item model.Chapter) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			if ctx.Err() != nil {
				return
			}

			fetched, err := FetchChapter(ctx, cfg, client, rule, item)
			if err == nil && fetched.Content != "" {
				filePath := generateChapterPath(saveDir, cfg.ExtName, digits, fetched)
				_ = os.WriteFile(filePath, []byte(fetched.Content), 0o644)
			}

			cur := completed.Add(1)
			if onProgress != nil && (cur%int64(notifyStep) == 0 || int(cur) == len(toc)) {
				onProgress(cur, len(toc))
			}
		}(ch)
	}
	wg.Wait()

	if ctx.Err() != nil {
		_ = os.RemoveAll(saveDir)
		return book, 0, fmt.Errorf("下载任务已取消")
	}

	if _, err := exporter.Export(ctx, cfg, book, saveDir); err != nil {
		return book, 0, err
	}
	if cfg.PreserveChapterCache == 0 && !strings.EqualFold(cfg.ExtName, "html") {
		_ = os.RemoveAll(saveDir)
	} else if strings.EqualFold(cfg.ExtName, "html") && cfg.PreserveChapterCache == 0 {
		_ = os.RemoveAll(saveDir)
	}

	elapsed := time.Since(startTime).Seconds()
	return book, elapsed, nil
}

func generateChapterPath(saveDir, extName string, digits int, ch model.Chapter) string {
	orderStr := fmt.Sprintf("%0*d", digits, ch.Order)
	title := SanitizeFileName(ch.Title)
	switch strings.ToLower(extName) {
	case "html":
		return filepath.Join(saveDir, orderStr+"_.html")
	case "txt":
		return filepath.Join(saveDir, orderStr+"_"+title+".txt")
	default:
		return filepath.Join(saveDir, orderStr+"_"+title+".html")
	}
}
