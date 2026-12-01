package crawler

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/zaofengyue/so-novel/internal/model"
	"golang.org/x/net/html/charset"
)

var userAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36 Edg/130.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:132.0) Gecko/20100101 Firefox/132.0",
}

var cfTitles = []string{
	"Just a moment...",
	"403 Forbidden",
	"Attention Required",
	"Checking your browser before accessing",
}

type HttpRouter struct {
	direct *http.Client
	proxy  *http.Client
}

func NewHttpRouter(cfg model.AppConfig) *HttpRouter {
	direct := &http.Client{
		Timeout: 60 * time.Second,
	}
	proxyClient := direct
	if cfg.ProxyEnabled == 1 && cfg.ProxyPort > 0 && strings.TrimSpace(cfg.ProxyHost) != "" {
		proxyURL, err := url.Parse(fmt.Sprintf("http://%s:%d", strings.TrimSpace(cfg.ProxyHost), cfg.ProxyPort))
		if err == nil {
			proxyClient = &http.Client{
				Timeout: 60 * time.Second,
				Transport: &http.Transport{
					Proxy: http.ProxyURL(proxyURL),
				},
			}
		}
	}
	return &HttpRouter{
		direct: direct,
		proxy:  proxyClient,
	}
}

func (r *HttpRouter) Select(rule model.Rule) *http.Client {
	if rule.NeedProxy {
		return r.proxy
	}
	return r.direct
}

func RandomUA() string {
	return userAgents[rand.Intn(len(userAgents))]
}

func DoRequest(ctx context.Context, client *http.Client, method, targetURL string, body io.Reader, contentType string, cookies string, timeoutSec int) (string, string, error) {
	if timeoutSec <= 0 {
		timeoutSec = 15
	}
	reqCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	if method == "" {
		method = http.MethodGet
	}
	req, err := http.NewRequestWithContext(reqCtx, strings.ToUpper(method), targetURL, body)
	if err != nil {
		return "", "", err
	}

	req.Header.Set("User-Agent", RandomUA())
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	if parsed, err := url.Parse(targetURL); err == nil && parsed.Scheme != "" && parsed.Host != "" {
		req.Header.Set("Referer", parsed.Scheme+"://"+parsed.Host)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if strings.TrimSpace(cookies) != "" {
		req.Header.Set("Cookie", cookies)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	utf8Reader, err := charset.NewReader(bytes.NewReader(raw), resp.Header.Get("Content-Type"))
	if err != nil {
		return string(raw), resp.Request.URL.String(), nil
	}
	decoded, err := io.ReadAll(utf8Reader)
	if err != nil {
		return string(raw), resp.Request.URL.String(), nil
	}
	return string(decoded), resp.Request.URL.String(), nil
}

func HasCF(htmlText string) bool {
	for _, t := range cfTitles {
		if strings.Contains(htmlText, t) {
			return true
		}
	}
	return false
}

func BypassCF(ctx context.Context, cfg model.AppConfig, targetURL string) (string, error) {
	if strings.TrimSpace(cfg.CfBypass) == "" {
		return "", fmt.Errorf("检测到 %s 存在 Cloudflare 验证，但未配置 cf-bypass", targetURL)
	}
	bypassEndpoint := strings.TrimRight(strings.TrimSpace(cfg.CfBypass), "/") + "/html?url=" + url.QueryEscape(targetURL)
	htmlBody, _, err := DoRequest(ctx, &http.Client{Timeout: 60 * time.Second}, http.MethodGet, bypassEndpoint, nil, "", "", 60)
	if err != nil {
		return "", fmt.Errorf("cf-bypass 请求失败: %w", err)
	}
	return htmlBody, nil
}
