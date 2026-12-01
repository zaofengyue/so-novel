package web

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zaofengyue/so-novel/internal/config"
	"github.com/zaofengyue/so-novel/internal/crawler"
	"github.com/zaofengyue/so-novel/internal/dsl"
	"github.com/zaofengyue/so-novel/internal/model"
	"github.com/zaofengyue/so-novel/internal/source"
)

type taskEntry struct {
	info   model.DownloadTaskInfo
	cancel context.CancelFunc
}

type TaskManager struct {
	mu      sync.RWMutex
	tasks   map[string]*taskEntry
	sem     chan struct{}
	cfgMgr  *config.Manager
	sources *source.Store
	sse     *SSEHub
}

func NewTaskManager(cfgMgr *config.Manager, sources *source.Store, sse *SSEHub) *TaskManager {
	workers := 2
	if raw := strings.TrimSpace(os.Getenv("SONOVEL_TASK_THREADS")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 1 && n <= 8 {
			workers = n
		}
	}
	return &TaskManager{
		tasks:   make(map[string]*taskEntry),
		sem:     make(chan struct{}, workers),
		cfgMgr:  cfgMgr,
		sources: sources,
		sse:     sse,
	}
}

func (m *TaskManager) Submit(bookURL, bookName, author, format, language string, concurrency, startChapter, endChapter *int) (model.DownloadTaskInfo, error) {
	trimmedURL := strings.TrimSpace(bookURL)
	if trimmedURL == "" {
		return model.DownloadTaskInfo{}, fmt.Errorf("书籍链接不能为空")
	}

	rule, err := m.sources.GetRuleByURL(trimmedURL)
	if err != nil {
		return model.DownloadTaskInfo{}, err
	}
	if rule.Disabled {
		return model.DownloadTaskInfo{}, fmt.Errorf("书源 %d (%s) 已被禁用", rule.ID, rule.Name)
	}
	if rule.Book != nil && (strings.Contains(rule.Book.URL, "@js:") || strings.Contains(rule.Book.URL, "@java:")) {
		if resolved, err := dsl.Run(rule.Book.URL, trimmedURL, true); err == nil && resolved != "" {
			trimmedURL = resolved
		}
	}

	cfg := m.cfgMgr.Snapshot()
	cfg.SourceId = rule.ID

	if strings.TrimSpace(format) != "" {
		ext := strings.ToLower(strings.TrimSpace(format))
		if ext != "epub" && ext != "txt" && ext != "html" {
			return model.DownloadTaskInfo{}, fmt.Errorf("Go 极简版不支持 %s 格式，可选: epub, txt, html", format)
		}
		cfg.ExtName = ext
	}
	if cfg.ExtName == "pdf" {
		cfg.ExtName = "epub"
	}
	if strings.TrimSpace(language) != "" {
		cfg.Language = strings.TrimSpace(language)
	}
	if concurrency != nil {
		maxAllowed := 100
		if cfg.Concurrency > 0 {
			maxAllowed = cfg.Concurrency
		}
		if *concurrency < 1 || *concurrency > maxAllowed {
			return model.DownloadTaskInfo{}, fmt.Errorf("并发数须在 1~%d 之间", maxAllowed)
		}
		cfg.Concurrency = *concurrency
	}
	if startChapter != nil && *startChapter < 1 {
		return model.DownloadTaskInfo{}, fmt.Errorf("起始章节必须大于等于 1")
	}
	if startChapter != nil && endChapter != nil && *startChapter > *endChapter {
		return model.DownloadTaskInfo{}, fmt.Errorf("起始章节不能大于结束章节")
	}

	taskID := newTaskID()
	now := time.Now().UnixMilli()
	displayBook := strings.TrimSpace(bookName)
	if displayBook == "" {
		displayBook = trimmedURL
	}
	info := model.DownloadTaskInfo{
		TaskID:       taskID,
		URL:          trimmedURL,
		SourceID:     rule.ID,
		SourceName:   rule.Name,
		BookName:     displayBook,
		Author:       strings.TrimSpace(author),
		Format:       cfg.ExtName,
		StartChapter: startChapter,
		EndChapter:   endChapter,
		Status:       model.TaskQueued,
		Message:      "排队中...",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	ctx, cancel := context.WithCancel(context.Background())
	entry := &taskEntry{info: info, cancel: cancel}

	m.mu.Lock()
	m.tasks[taskID] = entry
	m.mu.Unlock()
	m.broadcastUpdate(info)

	go m.run(ctx, entry, cfg, rule)
	return info, nil
}

func (m *TaskManager) run(ctx context.Context, entry *taskEntry, cfg model.AppConfig, rule model.Rule) {
	select {
	case m.sem <- struct{}{}:
		defer func() { <-m.sem }()
	case <-ctx.Done():
		m.setCancelled(entry, "已取消排队")
		return
	}

	if ctx.Err() != nil {
		m.setCancelled(entry, "已取消")
		return
	}

	m.updateTask(entry.info.TaskID, func(info *model.DownloadTaskInfo) {
		info.Status = model.TaskRunning
		info.Message = "正在解析目录与书籍信息..."
	})

	_, elapsed, err := crawler.CrawlBook(
		ctx,
		cfg,
		rule,
		entry.info.URL,
		entry.info.StartChapter,
		entry.info.EndChapter,
		func(book model.BookInfo) {
			m.updateTask(entry.info.TaskID, func(info *model.DownloadTaskInfo) {
				info.BookName = book.BookName
				info.Author = book.Author
			})
		},
		func(cur int64, total int) {
			m.updateTask(entry.info.TaskID, func(info *model.DownloadTaskInfo) {
				info.Completed = cur
				info.Total = total
				if info.Status == model.TaskRunning {
					if total > 0 && int(cur) >= total {
						info.Message = "正在打包生成电子书..."
					} else {
						info.Message = "正在下载章节..."
					}
				}
			})
		},
	)

	if err != nil {
		if ctx.Err() != nil {
			m.setCancelled(entry, "任务已取消")
			return
		}
		m.updateTask(entry.info.TaskID, func(info *model.DownloadTaskInfo) {
			info.Status = model.TaskFailed
			info.Message = err.Error()
		})
		return
	}

	rounded := math.Round(elapsed*100) / 100
	m.updateTask(entry.info.TaskID, func(info *model.DownloadTaskInfo) {
		info.Status = model.TaskCompleted
		info.ElapsedSeconds = &rounded
		info.Message = "下载完成"
	})
}

func (m *TaskManager) updateTask(taskID string, fn func(*model.DownloadTaskInfo)) {
	m.mu.Lock()
	entry, ok := m.tasks[taskID]
	if !ok {
		m.mu.Unlock()
		return
	}
	fn(&entry.info)
	entry.info.UpdatedAt = time.Now().UnixMilli()
	cp := entry.info
	m.mu.Unlock()

	m.broadcastUpdate(cp)
}

func (m *TaskManager) setCancelled(entry *taskEntry, msg string) {
	m.updateTask(entry.info.TaskID, func(info *model.DownloadTaskInfo) {
		info.Status = model.TaskCancelled
		info.Message = msg
	})
}

func (m *TaskManager) Cancel(taskID string) bool {
	m.mu.Lock()
	entry, ok := m.tasks[taskID]
	if !ok {
		m.mu.Unlock()
		return false
	}
	st := entry.info.Status
	if st == model.TaskCompleted || st == model.TaskFailed || st == model.TaskCancelled {
		m.mu.Unlock()
		return false
	}
	cancel := entry.cancel
	if st == model.TaskQueued {
		entry.info.Status = model.TaskCancelled
		entry.info.Message = "已取消排队"
	} else {
		entry.info.Message = "正在取消..."
	}
	entry.info.UpdatedAt = time.Now().UnixMilli()
	cp := entry.info
	m.mu.Unlock()

	cancel()
	m.broadcastUpdate(cp)
	return true
}

func (m *TaskManager) ClearFinished() int {
	m.mu.Lock()
	removed := 0
	for id, entry := range m.tasks {
		st := entry.info.Status
		if st == model.TaskCompleted || st == model.TaskFailed || st == model.TaskCancelled {
			delete(m.tasks, id)
			removed++
		}
	}
	m.mu.Unlock()

	m.sse.Broadcast(map[string]any{
		"type":  "task-snapshot",
		"tasks": m.List(),
	})
	return removed
}

func (m *TaskManager) List() []model.DownloadTaskInfo {
	m.mu.RLock()
	out := make([]model.DownloadTaskInfo, 0, len(m.tasks))
	for _, e := range m.tasks {
		out = append(out, e.info)
	}
	m.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt > out[j].CreatedAt
	})
	return out
}

func (m *TaskManager) broadcastUpdate(info model.DownloadTaskInfo) {
	m.sse.Broadcast(map[string]any{
		"type": "task-update",
		"task": info,
	})
}

func newTaskID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
