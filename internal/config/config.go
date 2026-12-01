package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/zaofengyue/so-novel/internal/model"
)

const Version = "2.0.0-beta"

type Manager struct {
	mu           sync.RWMutex
	configPath   string
	modeOverride string
	current      model.AppConfig
}

func NewManager(explicitPath string, modeOverride string) (*Manager, error) {
	path := resolveConfigPath(explicitPath)
	m := &Manager{
		configPath:   path,
		modeOverride: modeOverride,
	}
	if _, err := m.Reload(); err != nil {
		return nil, err
	}
	return m, nil
}

func resolveConfigPath(explicitPath string) string {
	candidates := []string{
		explicitPath,
		os.Getenv("SONOVEL_CONFIG_FILE"),
		"config.ini",
		filepath.Join("bundle", "config.ini"),
	}
	for _, c := range candidates {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if _, err := os.Stat(c); err == nil {
			abs, err := filepath.Abs(c)
			if err == nil {
				return abs
			}
			return c
		}
	}
	abs, _ := filepath.Abs("config.ini")
	return abs
}

func (m *Manager) ResolveLaunchMode() string {
	if strings.TrimSpace(m.modeOverride) != "" {
		return strings.TrimSpace(m.modeOverride)
	}
	if envMode := strings.TrimSpace(os.Getenv("SONOVEL_MODE")); envMode != "" {
		return envMode
	}
	return "tui"
}

func (m *Manager) Snapshot() model.AppConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.current
}

func (m *Manager) Reload() (model.AppConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	iniMap := parseINI(m.configPath)
	cfg := m.buildConfig(iniMap)
	m.current = cfg
	return cfg, nil
}

func (m *Manager) SaveAndReload(updated model.AppConfig) (model.AppConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	updates := buildINIUpdates(updated)
	if err := writeINIPreservingComments(m.configPath, updates); err != nil {
		return model.AppConfig{}, err
	}

	iniMap := parseINI(m.configPath)
	cfg := m.buildConfig(iniMap)
	m.current = cfg
	return cfg, nil
}

func (m *Manager) buildConfig(iniMap map[string]map[string]string) model.AppConfig {
	getStr := func(section, key, def string) string {
		if sec, ok := iniMap[section]; ok {
			if val, exists := sec[key]; exists && strings.TrimSpace(val) != "" {
				return strings.TrimSpace(val)
			}
		}
		return def
	}
	getInt := func(section, key string, def int) int {
		raw := getStr(section, key, "")
		if raw == "" {
			return def
		}
		n, err := strconv.Atoi(raw)
		if err != nil {
			return def
		}
		return n
	}

	mode := m.ResolveLaunchMode()
	webEnabled := getInt("web", "enabled", 0)
	if strings.EqualFold(mode, "web") {
		webEnabled = 1
	}

	return model.AppConfig{
		Version:              Version,
		AutoUpdate:           envInt("SONOVEL_AUTO_UPDATE", getInt("global", "auto-update", 0)),
		GhProxy:              envStr("SONOVEL_GH_PROXY", getStr("global", "gh-proxy", "")),
		CfBypass:             envStr("SONOVEL_CF_BYPASS", getStr("global", "cf-bypass", "")),
		DownloadPath:         envStr("SONOVEL_DOWNLOAD_PATH", getStr("download", "download-path", "downloads")),
		ExtName:              strings.ToLower(envStr("SONOVEL_EXTNAME", getStr("download", "extname", "epub"))),
		TxtEncoding:          envStr("SONOVEL_TXT_ENCODING", getStr("download", "txt-encoding", "UTF-8")),
		PreserveChapterCache: envInt("SONOVEL_PRESERVE_CHAPTER_CACHE", getInt("download", "preserve-chapter-cache", 0)),
		EnableProgressbar:    envInt("SONOVEL_ENABLE_PROGRESSBAR", getInt("download", "enable-progressbar", 1)),
		Language:             envStr("SONOVEL_LANGUAGE", getStr("source", "language", "zh-CN")),
		ActiveRules:          envStr("SONOVEL_ACTIVE_RULES", getStr("source", "active-rules", "main.json")),
		SourceId:             envInt("SONOVEL_SOURCE_ID", getInt("source", "source-id", -1)),
		SearchLimit:          envInt("SONOVEL_SEARCH_LIMIT", getInt("source", "search-limit", -1)),
		SearchFilter:         envInt("SONOVEL_SEARCH_FILTER", getInt("source", "search-filter", 1)),
		Concurrency:          envInt("SONOVEL_CONCURRENCY", getInt("crawl", "concurrency", -1)),
		MinInterval:          envInt("SONOVEL_MIN_INTERVAL", getInt("crawl", "min-interval", 200)),
		MaxInterval:          envInt("SONOVEL_MAX_INTERVAL", getInt("crawl", "max-interval", 400)),
		EnableRetry:          envInt("SONOVEL_ENABLE_RETRY", getInt("crawl", "enable-retry", 1)),
		MaxRetries:           envInt("SONOVEL_MAX_RETRIES", getInt("crawl", "max-retries", 3)),
		RetryMinInterval:     envInt("SONOVEL_RETRY_MIN_INTERVAL", getInt("crawl", "retry-min-interval", 2000)),
		RetryMaxInterval:     envInt("SONOVEL_RETRY_MAX_INTERVAL", getInt("crawl", "retry-max-interval", 4000)),
		WebEnabled:           webEnabled,
		WebHost:              envStr("SONOVEL_WEB_HOST", getStr("web", "host", "0.0.0.0")),
		WebPort:              envInt("SONOVEL_WEB_PORT", getInt("web", "port", 7765)),
		WebToken:             envStr("SONOVEL_WEB_TOKEN", getStr("web", "token", "")),
		QidianCookie:         envStr("SONOVEL_QIDIAN_COOKIE", getStr("cookie", "qidian", "")),
		ProxyEnabled:         envInt("SONOVEL_PROXY_ENABLED", getInt("proxy", "enabled", 0)),
		ProxyHost:            envStr("SONOVEL_PROXY_HOST", getStr("proxy", "host", "127.0.0.1")),
		ProxyPort:            envInt("SONOVEL_PROXY_PORT", getInt("proxy", "port", 7890)),
	}
}

func envStr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func parseINI(path string) map[string]map[string]string {
	out := make(map[string]map[string]string)
	data, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	section := ""
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			if _, ok := out[section]; !ok {
				out[section] = make(map[string]string)
			}
			continue
		}
		if section == "" {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		k := strings.TrimSpace(line[:idx])
		v := strings.TrimSpace(line[idx+1:])
		out[section][k] = v
	}
	return out
}

func buildINIUpdates(cfg model.AppConfig) map[string]map[string]string {
	optPosInt := func(v int) string {
		if v <= 0 {
			return ""
		}
		return strconv.Itoa(v)
	}
	ext := strings.ToLower(strings.TrimSpace(cfg.ExtName))
	if ext == "" {
		ext = "epub"
	}
	dlPath := strings.TrimSpace(cfg.DownloadPath)
	if dlPath == "" {
		dlPath = "downloads"
	}
	rules := strings.TrimSpace(cfg.ActiveRules)
	if rules == "" {
		rules = "main.json"
	}
	proxyHost := strings.TrimSpace(cfg.ProxyHost)
	if proxyHost == "" {
		proxyHost = "127.0.0.1"
	}

	updates := map[string]map[string]string{
		"global": {
			"auto-update": strconv.Itoa(cfg.AutoUpdate),
			"gh-proxy":    cfg.GhProxy,
			"cf-bypass":   cfg.CfBypass,
		},
		"download": {
			"download-path":          dlPath,
			"extname":                ext,
			"txt-encoding":           cfg.TxtEncoding,
			"preserve-chapter-cache": strconv.Itoa(cfg.PreserveChapterCache),
			"enable-progressbar":     strconv.Itoa(cfg.EnableProgressbar),
		},
		"source": {
			"language":      cfg.Language,
			"active-rules":  rules,
			"source-id":     optPosInt(cfg.SourceId),
			"search-limit":  optPosInt(cfg.SearchLimit),
			"search-filter": strconv.Itoa(cfg.SearchFilter),
		},
		"crawl": {
			"concurrency":        optPosInt(cfg.Concurrency),
			"min-interval":       strconv.Itoa(cfg.MinInterval),
			"max-interval":       strconv.Itoa(cfg.MaxInterval),
			"enable-retry":       strconv.Itoa(cfg.EnableRetry),
			"max-retries":        strconv.Itoa(cfg.MaxRetries),
			"retry-min-interval": strconv.Itoa(cfg.RetryMinInterval),
			"retry-max-interval": strconv.Itoa(cfg.RetryMaxInterval),
		},
		"web": {
			"token": cfg.WebToken,
		},
		"cookie": {
			"qidian": cfg.QidianCookie,
		},
		"proxy": {
			"enabled": strconv.Itoa(cfg.ProxyEnabled),
			"host":    proxyHost,
			"port":    optPosInt(cfg.ProxyPort),
		},
	}
	return updates
}

func writeINIPreservingComments(path string, updates map[string]map[string]string) error {
	var lines []string
	if data, err := os.ReadFile(path); err == nil {
		raw := strings.ReplaceAll(string(data), "\r\n", "\n")
		lines = strings.Split(strings.TrimSuffix(raw, "\n"), "\n")
	}

	formatKV := func(k, v string) string {
		if v == "" {
			return k + " ="
		}
		return fmt.Sprintf("%s = %s", k, v)
	}

	written := make(map[string]map[string]bool)
	markWritten := func(sec, k string) {
		if _, ok := written[sec]; !ok {
			written[sec] = make(map[string]bool)
		}
		written[sec][k] = true
	}

	var out []string
	currentSection := ""
	flushMissing := func(sec string) {
		secMap, ok := updates[sec]
		if !ok {
			return
		}
		for k, v := range secMap {
			if !written[sec][k] {
				out = append(out, formatKV(k, v))
				markWritten(sec, k)
			}
		}
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			if currentSection != "" {
				flushMissing(currentSection)
			}
			currentSection = strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			out = append(out, line)
			continue
		}
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, ";") && currentSection != "" {
			if eq := strings.IndexByte(line, '='); eq > 0 {
				key := strings.TrimSpace(line[:eq])
				if secMap, ok := updates[currentSection]; ok {
					if val, exists := secMap[key]; exists {
						out = append(out, formatKV(key, val))
						markWritten(currentSection, key)
						continue
					}
				}
			}
		}
		out = append(out, line)
	}

	if currentSection != "" {
		flushMissing(currentSection)
	}

	for sec, secMap := range updates {
		var missing []string
		for k, v := range secMap {
			if !written[sec][k] {
				missing = append(missing, formatKV(k, v))
			}
		}
		if len(missing) > 0 {
			if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
				out = append(out, "")
			}
			out = append(out, "["+sec+"]")
			out = append(out, missing...)
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.Join(out, "\n")+"\n"), 0o644)
}
