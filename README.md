<div align="center">
  <img src="assets/logo.png" style="width: 128px;"/>
  <h1 align="center">So Novel</h1>
  <h4 align="center">支持 TUI / CLI / 离线 WebUI 的网络小说搜索与导出工具</h4>
</div>

<div align="center">

[![GitHub License](https://img.shields.io/github/license/zaofengyue/so-novel?style=flat-square)](https://github.com/zaofengyue/so-novel/blob/main/LICENSE)
[![Latest Release](https://img.shields.io/github/v/release/zaofengyue/so-novel)](https://github.com/zaofengyue/so-novel/releases/latest)

</div>

## 概述

**So Novel** 是一款通用的网页内容处理与导出工具，支持从自定义书源规则中提取章节内容并导出为 **EPUB、TXT、HTML、PDF** 等标准电子书格式。

本分支在原版基础上重点增强了 **WebUI 与自托管能力**：
- **纯离线模块化 WebUI**：无需外网 CDN，内置聚合/单源搜索、URL 直链下载、章节范围选取、批量搜索入队。
- **异步任务队列与独立 SSE 进度**：多本并行/排队下载、支持取消与状态追踪，不再阻塞页面请求。
- **在线配置与书源热重载**：网页端直接修改 `config.ini` 并切换书源集，即时生效。
- **可选访问口令 & 环境变量配置**：支持 `SONOVEL_*` 环境变量与 WebUI 访问密码保护，适合 VPS / AlwaysData / Docker 部署。
- **隐私精简**：已移除原版启动时的静默设备信息上报。

---

## 快速安装与部署

所有预编译安装包（Windows `.exe` / `.zip`、Linux `x64/arm64`、macOS）及 Docker 镜像均通过 GitHub Actions 自动构建发布：
- Release 下载页：<https://github.com/zaofengyue/so-novel/releases>

### 🪟 Windows

1. **方式 1：安装程序（最简单）**
   - 在 [Releases](https://github.com/zaofengyue/so-novel/releases/latest) 下载 **`SoNovel-Setup-windows-x64.exe`**，双击安装即可（默认安装到当前用户目录，无需管理员权限，自动保留已有 `config.ini`）。
   - 安装后可通过桌面/开始菜单快捷方式启动 **SoNovel WebUI**（`start-webui.bat`）或 **终端模式**（`sonovel.exe`）。
2. **方式 2：免安装便携压缩包**
   - 下载 **`sonovel-windows.zip`**，解压后双击 `start-webui.bat` 启动网页版（`http://localhost:7765`），或双击 `sonovel.exe` 使用终端模式。
3. **方式 3：PowerShell 一键安装**
   ```powershell
   irm https://raw.githubusercontent.com/zaofengyue/so-novel/main/bin/windows-install.ps1 | iex
   ```

---

### 🐧 Linux VPS（支持一键后台 WebUI）

- **一键安装并后台运行 WebUI（推荐用于 VPS）**：
  ```bash
  bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/main/bin/linux-install.sh) --web
  ```
  - 默认安装到 `~/sonovel`，后台日志在 `~/sonovel/logs/webui.log`。
  - 停止服务：`cd ~/sonovel && bash run-webui.sh stop`
  - 若需公网访问，强烈建议设置访问口令（见下方环境变量 `SONOVEL_WEB_TOKEN`）或配合 Nginx/Caddy/SSH 端口转发使用。
- **一键安装并启动终端模式（TUI）**：
  ```bash
  bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/main/bin/linux-install.sh)
  ```
- **手动下载上传**：下载对应架构的 `sonovel-linux_x64.tar.gz`（或 `arm64`），解压后运行 `bash run-webui.sh --daemon` 或 `bash run-linux.sh`。

---

### ☁️ AlwaysData 虚拟机部署

AlwaysData 为标准 Linux (x64) 环境，支持**在线一键下载**或**本地下载压缩包后 SFTP 上传**：

1. **方式 A：SSH 登录 AlwaysData 一键安装**
   ```bash
   bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/main/bin/linux-install.sh) --alwaysdata
   ```
2. **方式 B：手动上传压缩包**
   - 从 GitHub Releases 下载 `sonovel-linux_x64.tar.gz`，上传至 AlwaysData（如 `~/sonovel` 目录）后解压：
     ```bash
     mkdir -p ~/sonovel && tar -xzf sonovel-linux_x64.tar.gz -C ~/sonovel --strip-components=1
     chmod +x ~/sonovel/*.sh ~/sonovel/runtime/bin/java
     ```
3. **在 AlwaysData 后台创建站点**
   - 进入 **Web → Sites → Add a site**，类型选择 **Custom command**：
   - **Command**：
     ```bash
     bash $HOME/sonovel/run-alwaysdata.sh
     ```
   - 脚本会自动读取 AlwaysData 注入的 `$IP` 与 `$PORT`，并限制 JVM 堆内存（默认 `-Xmx256m`）。
   - **安全建议**：在 AlwaysData 站点的环境变量或 `~/sonovel/config.ini` 中设置 `SONOVEL_WEB_TOKEN`（或 `[web] token = 你的密码`）防止被未授权访问。

---

### 🐳 Docker 部署（开箱即用 WebUI）

镜像默认以 **WebUI 模式** 启动，监听 `7765` 端口，支持 `linux/amd64` 和 `linux/arm64`：

- **GHCR 镜像**：`ghcr.io/zaofengyue/sonovel:latest`（手动触发 workflow 时为 `:dev`）
- **Docker Hub 镜像（可选）**：若在 GitHub 仓库 Secrets 配置了 `DOCKERHUB_USERNAME` 和 `DOCKERHUB_TOKEN`，Actions 会同步推送 `<username>/sonovel:latest`。

#### 方式 1：一条命令极简启动
```bash
docker run -d \
  --name sonovel \
  -p 7765:7765 \
  -e SONOVEL_WEB_TOKEN=你的访问密码 \
  -v sonovel_downloads:/sonovel/downloads \
  --restart unless-stopped \
  ghcr.io/zaofengyue/sonovel:latest
```

#### 方式 2：Docker Compose（推荐，NAS / 服务器持久化配置与书源）
```yaml
services:
  sonovel:
    image: ghcr.io/zaofengyue/sonovel:latest
    container_name: sonovel
    ports:
      - "7765:7765"
    environment:
      TZ: Asia/Shanghai
      SONOVEL_MODE: web
      SONOVEL_WEB_TOKEN: "" # 公网部署强烈建议设置访问口令
      SONOVEL_EXTNAME: epub
      JAVA_OPTS: "-Xmx512m"
    volumes:
      - ./downloads:/sonovel/downloads
      # 如需自定义 config.ini 或 rules，可取消下方挂载注释（需先准备好对应文件/目录）
      # - ./config.ini:/sonovel/config.ini
      # - ./rules:/sonovel/rules
    restart: unless-stopped
```

---

### 🍺 macOS

从 [Releases](https://github.com/zaofengyue/so-novel/releases) 下载 `sonovel-macos_arm64.tar.gz`（Apple Silicon）或 `sonovel-macos_x64.tar.gz`（Intel），解压后运行 `bash run-macos.sh`（WebUI 可使用 `-Dmode=web`）。

---

## 环境变量说明

程序支持通过环境变量覆盖 `config.ini` 配置（优先级：**JVM `-D` 参数 / 环境变量 > `config.ini` > 默认值**）：

| 环境变量 | 说明 | 默认值 / 示例 |
|---|---|---|
| `SONOVEL_MODE` | 启动模式：`web` \| `tui` \| `cli` | `tui`（Docker 镜像默认 `web`） |
| `SONOVEL_CONFIG_FILE` | 指定 `config.ini` 路径 | `./config.ini` |
| `SONOVEL_WEB_HOST` | Web 服务监听地址 | `0.0.0.0` |
| `SONOVEL_WEB_PORT` | Web 服务监听端口 | `7765` |
| `SONOVEL_WEB_TOKEN` | WebUI 访问口令（留空则免密） | 空（如 `my-secret-pass`） |
| `SONOVEL_DOWNLOAD_PATH` | 电子书下载保存目录 | `downloads` |
| `SONOVEL_EXTNAME` | 默认导出格式：`epub` \| `txt` \| `html` \| `pdf` | `epub` |
| `SONOVEL_TXT_ENCODING` | TXT 导出编码（如 `GBK`） | `UTF-8` |
| `SONOVEL_LANGUAGE` | 繁简转换目标语言：`zh-CN` \| `zh-TW` \| `zh-Hant` | 自动 |
| `SONOVEL_ACTIVE_RULES` | 激活的书源规则文件名 | `main.json` |
| `SONOVEL_CONCURRENCY` | 下载最大并发数（1~100） | `50` |
| `SONOVEL_SEARCH_LIMIT` | 单源搜索结果数量上限 | 不限 |
| `SONOVEL_SEARCH_FILTER` | 低相似度搜索结果过滤（`1` 开 `0` 关） | `1` |
| `SONOVEL_PROXY_ENABLED` | 启用 HTTP 代理（针对 `needProxy` 书源，`1` 开 `0` 关） | `0` |
| `SONOVEL_PROXY_HOST` | HTTP 代理主机 | `127.0.0.1` |
| `SONOVEL_PROXY_PORT` | HTTP 代理端口 | `7890` |
| `SONOVEL_CF_BYPASS` | Cloudflare 绕过服务地址 | 如 `http://127.0.0.1:8000` |
| `SONOVEL_QIDIAN_COOKIE` | 起点封面 Cookie（用于获取高清封面） | 空 |
| `JAVA_OPTS` | Docker / 启动脚本附加 JVM 参数 | 如 `-Xmx512m` |

---

## 自定义 JVM 系统属性与本地启动

| 参数 | 说明 | 默认值 |
|---|---|---|
| `-Dmode` | 启动模式，可选值：`tui`\|`cli`\|`web` | `tui` |
| `-Dconfig.file` | 配置文件路径 | `./config.ini` |

> Windows 终端编码配置文件为 [sonovel.l4j.ini](bundle/sonovel.l4j.ini)（简中 Windows 默认 `GBK`，繁中可改为 `Big5`）；Linux/macOS 启动脚本见 [run-linux.sh](bundle/run-linux.sh) / [run-webui.sh](bundle/run-webui.sh) / [run-macos.sh](bundle/run-macos.sh)。

---

## 阅读器与书源参考

- 书源说明与排查：[BOOK_SOURCES.md](./BOOK_SOURCES.md)
- 免责声明：[bundle/DISCLAIMER.md](bundle/DISCLAIMER.md)

> [!TIP]
> 推荐电子书阅读器：桌面端 [Readest](https://readest.com/)、[Koodo Reader](https://www.koodoreader.com/zh)、[Calibre](https://calibre-ebook.com/)；移动端 Readest、Apple Books、Moon+ Reader（静读天下）、Kindle。
