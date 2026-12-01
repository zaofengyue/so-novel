package web

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zaofengyue/so-novel/internal/config"
	"github.com/zaofengyue/so-novel/internal/crawler"
	"github.com/zaofengyue/so-novel/internal/dsl"
	"github.com/zaofengyue/so-novel/internal/model"
	"github.com/zaofengyue/so-novel/internal/source"
)

//go:embed static/*
var embeddedStatic embed.FS

const authCookieName = "sonovel_token"

type Server struct {
	cfgMgr  *config.Manager
	sources *source.Store
	sse     *SSEHub
	tasks   *TaskManager
}

func NewServer(cfgMgr *config.Manager, sources *source.Store) *Server {
	sse := NewSSEHub()
	tasks := NewTaskManager(cfgMgr, sources, sse)
	return &Server{
		cfgMgr:  cfgMgr,
		sources: sources,
		sse:     sse,
		tasks:   tasks,
	}
}

func (s *Server) Start() error {
	cfg := s.cfgMgr.Snapshot()
	host := cfg.WebHost
	if strings.TrimSpace(host) == "" {
		host = "0.0.0.0"
	}
	addr := fmt.Sprintf("%s:%d", host, cfg.WebPort)

	mux := http.NewServeMux()
	staticRoot, err := fs.Sub(embeddedStatic, "static")
	if err != nil {
		return err
	}
	fileServer := http.FileServer(http.FS(staticRoot))

	mux.HandleFunc("/auth/status", s.handleAuthStatus)
	mux.HandleFunc("/auth/login", s.handleAuthLogin)
	mux.HandleFunc("/auth/logout", s.handleAuthLogout)

	mux.HandleFunc("/config", s.withAuth(s.handleConfig))
	mux.HandleFunc("/search/aggregated", s.withAuth(s.handleAggregatedSearch))
	mux.HandleFunc("/search/single", s.withAuth(s.handleSingleSearch))
	mux.HandleFunc("/book-toc", s.withAuth(s.handleBookToc))
	mux.HandleFunc("/book-fetch", s.withAuth(s.handleBookFetch))
	mux.HandleFunc("/batch-download", s.withAuth(s.handleBatchDownload))
	mux.HandleFunc("/tasks", s.withAuth(s.handleTasks))
	mux.HandleFunc("/tasks/cancel", s.withAuth(s.handleTaskCancel))
	mux.HandleFunc("/tasks/clear", s.withAuth(s.handleTaskClear))
	mux.HandleFunc("/download-progress", s.withAuth(s.handleSSE))
	mux.HandleFunc("/local-books", s.withAuth(s.handleLocalBooks))
	mux.HandleFunc("/book-download", s.withAuth(s.handleBookDownload))
	mux.HandleFunc("/book-delete", s.withAuth(s.handleBookDelete))
	mux.HandleFunc("/sources", s.withAuth(s.handleSources))
	mux.HandleFunc("/sources/check", s.withAuth(s.handleSourcesCheck))
	mux.HandleFunc("/sources/files", s.withAuth(s.handleSourceFiles))
	mux.HandleFunc("/sources/reload", s.withAuth(s.handleSourcesReload))
	mux.HandleFunc("/suggestion", s.withAuth(s.handleSuggestion))

	mux.Handle("/", fileServer)

	displayHost := host
	if displayHost == "0.0.0.0" {
		displayHost = "localhost"
	}
	accessUrl := fmt.Sprintf("http://%s:%d/", displayHost, cfg.WebPort)
	isDesktopWebUI := strings.Contains(strings.ToLower(filepath.Base(os.Args[0])), "webui")

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if isDesktopWebUI {
			openBrowser(accessUrl)
			return nil
		}
		return err
	}

	fmt.Printf("SoNovel v%s (Go)\n", cfg.Version)
	fmt.Printf("✔ Web server started -> %s\n", accessUrl)
	if strings.TrimSpace(cfg.WebToken) != "" {
		fmt.Println("🔒 WebUI 访问口令鉴权已开启")
	}
	if isDesktopWebUI || os.Getenv("SONOVEL_OPEN_BROWSER") == "1" {
		go openBrowser(accessUrl)
	}
	return http.Serve(ln, mux)
}

func openBrowser(targetURL string) {
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL).Start()
	case "darwin":
		_ = exec.Command("open", targetURL).Start()
	}
}

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		expected := s.cfgMgr.Snapshot().WebToken
		if strings.TrimSpace(expected) == "" || isAuthenticated(r, expected) {
			next(w, r)
			return
		}
		writeError(w, http.StatusUnauthorized, "未授权：请输入 WebUI 访问口令")
	}
}

func isAuthenticated(r *http.Request, expected string) bool {
	candidate := r.Header.Get("X-Auth-Token")
	if candidate == "" {
		candidate = r.URL.Query().Get("token")
	}
	if candidate == "" {
		if c, err := r.Cookie(authCookieName); err == nil {
			candidate = c.Value
		}
	}
	if candidate == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(candidate)) == 1
}

func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	expected := s.cfgMgr.Snapshot().WebToken
	required := strings.TrimSpace(expected) != ""
	writeOK(w, map[string]bool{
		"required":      required,
		"authenticated": !required || isAuthenticated(r, expected),
	})
}

func (s *Server) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	expected := s.cfgMgr.Snapshot().WebToken
	if strings.TrimSpace(expected) == "" {
		writeOK(w, map[string]bool{"authenticated": true})
		return
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if subtle.ConstantTimeCompare([]byte(expected), []byte(body.Token)) != 1 {
		writeError(w, http.StatusUnauthorized, "访问口令错误")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     authCookieName,
		Value:    body.Token,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   7 * 24 * 3600,
		SameSite: http.SameSiteLaxMode,
	})
	writeOK(w, map[string]bool{"authenticated": true})
}

func (s *Server) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     authCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
	writeOK(w, map[string]bool{"authenticated": false})
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		cfg := s.cfgMgr.Snapshot()
		if strings.TrimSpace(cfg.WebToken) != "" {
			cfg.WebToken = "******"
		}
		writeOK(w, cfg)
		return
	}
	if r.Method == http.MethodPost {
		var updated model.AppConfig
		if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
			writeError(w, http.StatusBadRequest, "配置格式无效")
			return
		}
		ext := strings.ToLower(strings.TrimSpace(updated.ExtName))
		if ext != "" && ext != "epub" && ext != "txt" && ext != "html" {
			writeError(w, http.StatusBadRequest, "Go 极简版仅支持 epub / txt / html 格式")
			return
		}
		if updated.MinInterval > updated.MaxInterval && updated.MaxInterval > 0 {
			writeError(w, http.StatusBadRequest, "最小抓取间隔不能大于最大抓取间隔")
			return
		}
		if updated.WebToken == "******" {
			updated.WebToken = s.cfgMgr.Snapshot().WebToken
		}
		reloaded, err := s.cfgMgr.SaveAndReload(updated)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "保存配置失败: "+err.Error())
			return
		}
		s.sources.Reload()
		if strings.TrimSpace(reloaded.WebToken) != "" {
			reloaded.WebToken = "******"
		}
		writeOK(w, reloaded)
		return
	}
	writeError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
}

func (s *Server) handleAggregatedSearch(w http.ResponseWriter, r *http.Request) {
	kw := strings.TrimSpace(r.URL.Query().Get("kw"))
	if kw == "" {
		writeOK(w, []model.SearchResult{})
		return
	}
	rules, err := s.sources.GetSearchableRules()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	cfg := s.cfgMgr.Snapshot()
	router := crawler.NewHttpRouter(cfg)
	results := crawler.AggregatedSearch(r.Context(), cfg, router, rules, kw)

	if limitStr := strings.TrimSpace(r.URL.Query().Get("searchLimit")); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			if cfg.SearchLimit > 0 && limit > cfg.SearchLimit {
				limit = cfg.SearchLimit
			}
			if limit < len(results) {
				results = results[:limit]
			}
		}
	}
	if results == nil {
		results = []model.SearchResult{}
	}
	writeOK(w, results)
}

func (s *Server) handleSingleSearch(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(r.URL.Query().Get("sourceId"))
	kw := strings.TrimSpace(r.URL.Query().Get("kw"))
	if idStr == "" || kw == "" {
		writeError(w, http.StatusBadRequest, "sourceId 与搜索关键词不能为空")
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "sourceId 必须为整数")
		return
	}
	rule, err := s.sources.GetRuleByID(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg := s.cfgMgr.Snapshot()
	router := crawler.NewHttpRouter(cfg)
	results, err := crawler.SearchSingle(r.Context(), cfg, router, rule, kw)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "单源搜索失败: "+err.Error())
		return
	}
	sorted := crawler.FilterAndSortSearch(results, kw, cfg.SearchFilter == 1)
	if limitStr := strings.TrimSpace(r.URL.Query().Get("searchLimit")); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit < len(sorted) {
			sorted = sorted[:limit]
		}
	}
	if sorted == nil {
		sorted = []model.SearchResult{}
	}
	writeOK(w, sorted)
}

func (s *Server) handleBookToc(w http.ResponseWriter, r *http.Request) {
	targetURL := strings.TrimSpace(r.URL.Query().Get("url"))
	if targetURL == "" {
		writeError(w, http.StatusBadRequest, "书籍链接不能为空")
		return
	}
	rule, err := s.sources.GetRuleByURL(targetURL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if rule.Book != nil && (strings.Contains(rule.Book.URL, "@js:") || strings.Contains(rule.Book.URL, "@java:")) {
		if resolved, err := dsl.Run(rule.Book.URL, targetURL, true); err == nil && resolved != "" {
			targetURL = resolved
		}
	}
	cfg := s.cfgMgr.Snapshot()
	client := crawler.NewHttpRouter(cfg).Select(rule)
	book, err := crawler.ParseBook(r.Context(), cfg, client, rule, targetURL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	toc, err := crawler.ParseToc(r.Context(), cfg, client, rule, targetURL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	firstCh, lastCh := "", ""
	if len(toc) > 0 {
		firstCh = toc[0].Title
		lastCh = toc[len(toc)-1].Title
	}
	writeOK(w, map[string]any{
		"url":           targetURL,
		"sourceId":      rule.ID,
		"sourceName":    rule.Name,
		"bookName":      book.BookName,
		"author":        book.Author,
		"latestChapter": book.LatestChapter,
		"chapterCount":  len(toc),
		"firstChapter":  firstCh,
		"lastChapter":   lastCh,
	})
}

func (s *Server) handleBookFetch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	conc, err := parseOptionalInt(q.Get("concurrency"), "并发数必须为整数")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	startCh, err := parseOptionalInt(q.Get("startChapter"), "起始章节必须为整数")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	endCh, err := parseOptionalInt(q.Get("endChapter"), "结束章节必须为整数")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	task, err := s.tasks.Submit(
		q.Get("url"),
		q.Get("bookName"),
		q.Get("author"),
		q.Get("format"),
		q.Get("language"),
		conc,
		startCh,
		endCh,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeOK(w, task)
}

func (s *Server) handleBatchDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var body model.BatchDownloadRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Lines) == 0 {
		writeError(w, http.StatusBadRequest, "请至少输入一行书名信息")
		return
	}

	cfg := s.cfgMgr.Snapshot()
	router := crawler.NewHttpRouter(cfg)
	var searchable []model.Rule
	if body.SourceID == nil || *body.SourceID <= 0 {
		var err error
		searchable, err = s.sources.GetSearchableRules()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	queued := []model.DownloadTaskInfo{}
	notFound := []string{}

	for _, raw := range body.Lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		bookName := fields[0]
		author := ""
		if len(fields) > 1 {
			author = fields[1]
		}

		var results []model.SearchResult
		if body.SourceID != nil && *body.SourceID > 0 {
			rule, err := s.sources.GetRuleByID(*body.SourceID)
			if err == nil {
				results, _ = crawler.SearchSingle(r.Context(), cfg, router, rule, bookName)
			}
		} else {
			results = crawler.AggregatedSearch(r.Context(), cfg, router, searchable, bookName)
		}

		var matched *model.SearchResult
		for i := range results {
			sr := &results[i]
			if sr.BookName == bookName && (author == "" || sr.Author == author) {
				matched = sr
				break
			}
		}
		if matched == nil {
			notFound = append(notFound, line)
			continue
		}

		task, err := s.tasks.Submit(matched.URL, matched.BookName, matched.Author, body.Format, body.Language, body.Concurrency, nil, nil)
		if err != nil {
			notFound = append(notFound, line)
			continue
		}
		queued = append(queued, task)
	}

	writeOK(w, map[string]any{
		"queuedTasks": queued,
		"notFound":    notFound,
	})
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	writeOK(w, s.tasks.List())
}

func (s *Server) handleTaskCancel(w http.ResponseWriter, r *http.Request) {
	taskID := strings.TrimSpace(r.URL.Query().Get("taskId"))
	if taskID == "" {
		writeError(w, http.StatusBadRequest, "taskId 不能为空")
		return
	}
	writeOK(w, map[string]bool{"cancelled": s.tasks.Cancel(taskID)})
}

func (s *Server) handleTaskClear(w http.ResponseWriter, r *http.Request) {
	writeOK(w, map[string]int{"cleared": s.tasks.ClearFinished()})
}

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	s.sse.ServeSSE(w, r, s.tasks.List)
}

func (s *Server) handleLocalBooks(w http.ResponseWriter, r *http.Request) {
	dlPath := s.cfgMgr.Snapshot().DownloadPath
	entries, err := os.ReadDir(dlPath)
	list := []model.LocalBookItem{}
	if err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			list = append(list, model.LocalBookItem{
				Name:      e.Name(),
				Size:      info.Size(),
				Timestamp: info.ModTime().UnixMilli(),
			})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Timestamp > list[j].Timestamp
	})
	writeOK(w, list)
}

func (s *Server) handleBookDownload(w http.ResponseWriter, r *http.Request) {
	filename := strings.TrimSpace(r.URL.Query().Get("filename"))
	if filename == "" {
		writeError(w, http.StatusBadRequest, "参数文件名不可为空")
		return
	}
	target, err := safeJoinUnder(s.cfgMgr.Snapshot().DownloadPath, filename)
	if err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	info, err := os.Stat(target)
	if err != nil || info.IsDir() {
		writeError(w, http.StatusNotFound, "文件不存在")
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filepath.Base(target)))
	http.ServeFile(w, r, target)
}

func (s *Server) handleBookDelete(w http.ResponseWriter, r *http.Request) {
	filename := strings.TrimSpace(r.URL.Query().Get("filename"))
	if filename == "" {
		writeError(w, http.StatusBadRequest, "filename 参数不能为空")
		return
	}
	target, err := safeJoinUnder(s.cfgMgr.Snapshot().DownloadPath, filename)
	if err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	if _, err := os.Stat(target); err != nil {
		writeError(w, http.StatusNotFound, "文件不存在")
		return
	}
	if err := os.Remove(target); err != nil {
		writeError(w, http.StatusInternalServerError, "文件删除失败: "+err.Error())
		return
	}
	writeOK(w, nil)
}

func (s *Server) handleSources(w http.ResponseWriter, r *http.Request) {
	list, err := s.sources.GetActivatedSources()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, list)
}

func (s *Server) handleSourcesCheck(w http.ResponseWriter, r *http.Request) {
	router := crawler.NewHttpRouter(s.cfgMgr.Snapshot())
	list, err := s.sources.CheckAvailability(router.Select)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, list)
}

func (s *Server) handleSourceFiles(w http.ResponseWriter, r *http.Request) {
	writeOK(w, map[string]any{
		"activeRules": s.cfgMgr.Snapshot().ActiveRules,
		"files":       s.sources.ListRuleFiles(),
	})
}

func (s *Server) handleSourcesReload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	s.sources.Reload()
	list, err := s.sources.GetActivatedSources()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, list)
}

func (s *Server) handleSuggestion(w http.ResponseWriter, r *http.Request) {
	kw := strings.TrimSpace(r.URL.Query().Get("kw"))
	if kw == "" {
		writeOK(w, []string{})
		return
	}
	endpoint := "https://www.baidu.com/sugrec?prod=pc&wd=" + url.QueryEscape(kw)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, endpoint, nil)
	if err != nil {
		writeOK(w, []string{})
		return
	}
	req.Header.Set("User-Agent", crawler.RandomUA())
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		writeOK(w, []string{})
		return
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		writeOK(w, []string{})
		return
	}
	var parsed struct {
		G []struct {
			Q string `json:"q"`
		} `json:"g"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		writeOK(w, []string{})
		return
	}
	out := make([]string, 0, 10)
	for _, item := range parsed.G {
		if strings.TrimSpace(item.Q) != "" {
			out = append(out, item.Q)
			if len(out) >= 10 {
				break
			}
		}
	}
	writeOK(w, out)
}

func safeJoinUnder(baseDir, filename string) (string, error) {
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", fmt.Errorf("非法目录")
	}
	absTarget, err := filepath.Abs(filepath.Join(absBase, filename))
	if err != nil {
		return "", fmt.Errorf("非法路径")
	}
	if !strings.HasPrefix(absTarget, absBase+string(filepath.Separator)) {
		return "", fmt.Errorf("非法路径")
	}
	return absTarget, nil
}

func parseOptionalInt(raw, errMsg string) (*int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return nil, fmt.Errorf("%s", errMsg)
	}
	return &v, nil
}

func writeOK(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, map[string]any{
		"code":    200,
		"message": "OK",
		"data":    data,
	})
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{
		"code":    code,
		"message": msg,
		"data":    nil,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
