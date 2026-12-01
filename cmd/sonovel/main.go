package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/zaofengyue/so-novel/internal/config"
	"github.com/zaofengyue/so-novel/internal/crawler"
	"github.com/zaofengyue/so-novel/internal/dsl"
	"github.com/zaofengyue/so-novel/internal/model"
	"github.com/zaofengyue/so-novel/internal/source"
	"github.com/zaofengyue/so-novel/internal/web"
)

func main() {
	modeFlag := flag.String("mode", "", "启动模式: web|tui|cli")
	configFlag := flag.String("config", "", "配置文件路径 (默认 config.ini)")
	urlFlag := flag.String("u", "", "CLI 模式：书籍详情页链接")
	urlLongFlag := flag.String("url", "", "CLI 模式：书籍详情页链接")
	extFlag := flag.String("e", "epub", "CLI 模式：导出格式 (epub|txt|html)")
	extLongFlag := flag.String("ext", "", "CLI 模式：导出格式 (epub|txt|html)")
	verFlag := flag.Bool("v", false, "显示版本号")
	verLongFlag := flag.Bool("version", false, "显示版本号")
	flag.Parse()

	if *verFlag || *verLongFlag {
		fmt.Printf("SoNovel v%s (Go)\n", config.Version)
		return
	}

	if *modeFlag == "" && strings.Contains(strings.ToLower(filepath.Base(os.Args[0])), "webui") {
		*modeFlag = "web"
	}

	cfgMgr, err := config.NewManager(*configFlag, *modeFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}
	sources := source.NewStore(cfgMgr)
	cfg := cfgMgr.Snapshot()

	bookURL := strings.TrimSpace(*urlLongFlag)
	if bookURL == "" {
		bookURL = strings.TrimSpace(*urlFlag)
	}
	extName := strings.TrimSpace(*extLongFlag)
	if extName == "" {
		extName = strings.TrimSpace(*extFlag)
	}

	launchMode := strings.ToLower(cfgMgr.ResolveLaunchMode())
	if bookURL != "" || launchMode == "cli" {
		if err := runCLI(cfgMgr, sources, bookURL, extName); err != nil {
			fmt.Fprintf(os.Stderr, "❌ 下载失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if cfg.WebEnabled == 1 || launchMode == "web" {
		srv := web.NewServer(cfgMgr, sources)
		if err := srv.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "✖ Web 服务启动失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	runTUI(cfgMgr, sources)
}

func runCLI(cfgMgr *config.Manager, sources *source.Store, bookURL, extName string) error {
	if bookURL == "" {
		return fmt.Errorf("请通过 -u 或 --url 指定书籍详情页链接")
	}
	rule, err := sources.GetRuleByURL(bookURL)
	if err != nil {
		return err
	}
	if rule.Book != nil && (strings.Contains(rule.Book.URL, "@js:") || strings.Contains(rule.Book.URL, "@java:")) {
		if resolved, err := dsl.Run(rule.Book.URL, bookURL, true); err == nil && resolved != "" {
			bookURL = resolved
		}
	}
	cfg := cfgMgr.Snapshot()
	cfg.SourceId = rule.ID
	if extName != "" {
		cfg.ExtName = strings.ToLower(extName)
	}

	fmt.Printf("下载链接: %s，格式: %s\n", bookURL, cfg.ExtName)
	book, elapsed, err := crawler.CrawlBook(context.Background(), cfg, rule, bookURL, nil, nil,
		func(b model.BookInfo) {
			fmt.Printf("<== 《%s》(%s)，开始下载...\n", b.BookName, b.Author)
		},
		func(cur int64, total int) {
			if total > 0 {
				fmt.Printf("\r进度: %d / %d (%.0f%%)", cur, total, float64(cur)*100/float64(total))
			}
		},
	)
	if err != nil {
		return err
	}
	fmt.Printf("\n<== 完成！《%s》(%s) 耗时 %.2fs\n", book.BookName, book.Author, elapsed)
	return nil
}

func runTUI(cfgMgr *config.Manager, sources *source.Store) {
	scanner := bufio.NewScanner(os.Stdin)
	readLine := func(prompt string) string {
		fmt.Print(prompt)
		if !scanner.Scan() {
			return ""
		}
		return strings.TrimSpace(scanner.Text())
	}

	cfg := cfgMgr.Snapshot()
	fmt.Printf("\n=== SoNovel v%s (Go 极简版) ===\n", cfg.Version)
	fmt.Printf("激活规则: %s | 导出格式: %s | 下载目录: %s\n", cfg.ActiveRules, cfg.ExtName, cfg.DownloadPath)

	for {
		fmt.Println("\nq.聚合搜索   w.指定书源/URL   a.书源一览   d.查看配置   z.退出")
		cmd := strings.ToLower(readLine("==> 请输入功能序号: "))
		switch cmd {
		case "q":
			kw := readLine("==> 请输入书名或作者: ")
			if kw == "" {
				continue
			}
			rules, err := sources.GetSearchableRules()
			if err != nil {
				fmt.Println("❌ 加载书源失败:", err)
				continue
			}
			cfg = cfgMgr.Snapshot()
			results := crawler.AggregatedSearch(context.Background(), cfg, crawler.NewHttpRouter(cfg), rules, kw)
			if len(results) == 0 {
				fmt.Println("搜索结果为空。")
				continue
			}
			for i, sr := range results {
				fmt.Printf("%3d. 《%s》 (%s) [%d:%s] %s\n", i+1, sr.BookName, sr.Author, sr.SourceID, sr.SourceName, sr.LatestChapter)
			}
			idxStr := readLine("==> 输入下载序号 (0 取消): ")
			idx, err := strconv.Atoi(idxStr)
			if err != nil || idx <= 0 || idx > len(results) {
				continue
			}
			selected := results[idx-1]
			if err := runCLI(cfgMgr, sources, selected.URL, cfg.ExtName); err != nil {
				fmt.Println("❌ 下载失败:", err)
			}
		case "w":
			targetURL := readLine("==> 请输入书籍详情页 URL: ")
			if targetURL == "" {
				continue
			}
			if err := runCLI(cfgMgr, sources, targetURL, cfgMgr.Snapshot().ExtName); err != nil {
				fmt.Println("❌ 下载失败:", err)
			}
		case "a":
			router := crawler.NewHttpRouter(cfgMgr.Snapshot())
			list, err := sources.CheckAvailability(router.Select)
			if err != nil {
				fmt.Println("❌ 检测失败:", err)
				continue
			}
			for _, s := range list {
				delay := "-"
				if s.Delay != nil {
					if *s.Delay < 0 {
						delay = "超时/失败"
					} else {
						delay = fmt.Sprintf("%dms (%d)", *s.Delay, *s.Code)
					}
				}
				fmt.Printf("%2d. %-16s | %-8s | %s\n", s.ID, s.Name, delay, s.URL)
			}
		case "d":
			b, _ := json.MarshalIndent(cfgMgr.Snapshot(), "", "  ")
			fmt.Println(string(b))
		case "z":
			fmt.Println("<== Bye :)")
			return
		default:
			fmt.Println("无效的功能序号，请重新输入")
		}
	}
}
