<div align="center">
  <img src="assets/logo.png" style="width: 128px;"/>
  <h1 align="center">So Novel (Go Beta 极简版)</h1>
  <h4 align="center">超轻量单文件 · 低内存 · 支持 256MB 容器 / CT8 / AlwaysData / VPS / Windows</h4>
</div>

## 概述

这是 **So Novel 的 Go 语言极简版（`beta` 分支）**，专为 **256MB 低内存容器平台、CT8（FreeBSD）、AlwaysData、轻量 VPS** 优化：
- **极低内存占用**：纯 Go 静态编译（`CGO_ENABLED=0`），空闲仅约 **15~30MB** 内存，无需安装 JRE/Java，无需 Docker 也能在 VPS/FreeBSD 直接运行。
- **单文件极简镜像**：Docker 基于 `alpine:3.20` 构建，镜像体积约 **25~30MB**（对比 Java 版 ~330MB），默认即以 WebUI 启动。
- **保留核心能力**：
  - 纯离线模块化 WebUI（聚合/单源搜索、URL 直链、章节范围、批量入队、SSE 实时进度、在线配置热重载、可选口令登录）；
  - 兼容原版 `rules/*.json`（CSS Selector、XPath、`@js:`（Goja）、`base64.decode()`）；
  - 导出格式：**EPUB / TXT（支持 UTF-8 & GBK）/ HTML（Zip）**。
- **与 `main`（Java 版）差异**：
  - 去掉了高内存占用的 `PDF` 导出、`HanLP` 繁简词典与 C++ `Javet` V8 引擎（改用纯 Go `goja`）；极少数依赖 ES2020+ 高级语法的 `@js:` 书源规则若不兼容请使用 `main` 分支。

---

## 快速安装与部署

### 🐳 Docker（推荐用于 256MB 容器平台 & NAS）

```bash
docker run -d \
  --name sonovel-go \
  -p 7765:7765 \
  -e SONOVEL_WEB_TOKEN=你的访问密码 \
  -e SONOVEL_CONCURRENCY=10 \
  -v sonovel_downloads:/sonovel/downloads \
  --restart unless-stopped \
  ghcr.io/zaofengyue/sonovel:beta
```
*(若仓库 Secrets 配置了 `DOCKERHUB_USERNAME` 与 `DOCKERHUB_TOKEN`，Actions 会同步推送 `<username>/sonovel:beta`。)*

### 🐧 Linux VPS / AlwaysData / FreeBSD (CT8) 一键安装

- **Linux VPS / CT8 后台启动 WebUI**：
  ```bash
  bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/beta/bin/linux-install.sh) --web
  ```
- **AlwaysData 部署**：
  ```bash
  bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/beta/bin/linux-install.sh) --alwaysdata
  ```
  AlwaysData 后台创建站点（Custom command）填入：`bash $HOME/sonovel-go/run-alwaysdata.sh`

### 🪟 Windows

- 从 [beta-latest Release](https://github.com/zaofengyue/so-novel/releases/tag/beta-latest) 下载 `sonovel-beta-windows-x64.zip`，解压后双击 `start-webui.bat` 启动网页版，或运行 `sonovel.exe`。
- 或 PowerShell 一键安装：
  ```powershell
  irm https://raw.githubusercontent.com/zaofengyue/so-novel/beta/bin/windows-install.ps1 | iex
  ```

---

## 环境变量说明

| 环境变量 | 说明 | 默认值 |
|---|---|---|
| `SONOVEL_MODE` | 启动模式：`web` \| `tui` \| `cli` | `tui`（Docker 默认 `web`） |
| `SONOVEL_CONFIG_FILE` | `config.ini` 路径 | `./config.ini` |
| `SONOVEL_WEB_HOST` | Web 监听地址 | `0.0.0.0` |
| `SONOVEL_WEB_PORT` | Web 监听端口 | `7765` |
| `SONOVEL_WEB_TOKEN` | WebUI 访问口令（留空免密） | 空 |
| `SONOVEL_DOWNLOAD_PATH` | 下载目录 | `downloads` |
| `SONOVEL_EXTNAME` | 默认格式：`epub` \| `txt` \| `html` | `epub` |
| `SONOVEL_TXT_ENCODING` | TXT 编码（如 `GBK`） | `UTF-8` |
| `SONOVEL_ACTIVE_RULES` | 激活书源规则文件 | `main.json` |
| `SONOVEL_CONCURRENCY` | 单书章节并发数 | `20` |
| `SONOVEL_TASK_THREADS` | Web 队列最大同时下载书数（1~8） | `2` |
| `SONOVEL_PROXY_ENABLED` | 启用 HTTP 代理（针对 `needProxy` 书源） | `0` |
| `SONOVEL_PROXY_HOST` / `PORT` | HTTP 代理地址与端口 | `127.0.0.1` / `7890` |
| `SONOVEL_CF_BYPASS` | Cloudflare 绕过服务地址 | 空 |
