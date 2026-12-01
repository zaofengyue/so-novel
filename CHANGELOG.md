## v1.12.2 (2026-12-01)

### ✨ Features

- 升级离线 WebUI（无外链 CDN，支持批量下载、单源精确搜索、目录预览、在线配置热更新、异步任务队列与实时进度推送）
- 新增 Windows 无黑窗启动器 `sonovel-webui.exe`（自动打开浏览器 + 系统托盘菜单）及一键安装包 `SoNovel-Setup-windows-x64.exe`
- 新增环境变量配置覆盖（`SONOVEL_*`）、可选 WebUI Token 鉴权、Linux/VPS 与 AlwaysData 启动脚本
- 支持 GitHub Actions 一键手动触发发布正式版标签、多平台包、`.exe` 安装包与 Docker 镜像

### ♻️ Refactor & Fixes

- 重构爬虫上下文与下载生命周期，移除第三方遥测统计依赖，修复代理路由与并发异常退出问题
- 修正 `Releases` 自动匹配当前版本更新日志，避免发布说明显示旧版本内容
