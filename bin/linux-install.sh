#!/bin/bash
set -e

# ==========================================================
# SoNovel Go Beta 一键安装脚本 (Linux VPS / AlwaysData / FreeBSD CT8)
# 用法:
#   默认 TUI:       bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/beta/bin/linux-install.sh)
#   VPS 后台 WebUI: bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/beta/bin/linux-install.sh) --web
#   AlwaysData/CT8: bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/beta/bin/linux-install.sh) --alwaysdata
# ==========================================================

REPO="zaofengyue/so-novel"
TAG="${SONOVEL_RELEASE_TAG:-beta-latest}"
MODE="tui"
INSTALL_DIR="${INSTALL_DIR:-$HOME/sonovel-go}"

for arg in "$@"; do
  case "$arg" in
    --web) MODE="web" ;;
    --alwaysdata|--ct8) MODE="alwaysdata" ;;
    --dir=*) INSTALL_DIR="${arg#*=}" ;;
  esac
done

OS=$(uname -s)
ARCH=$(uname -m)
PLATFORM=""

case "$OS" in
  Linux)
    case "$ARCH" in
      x86_64) PLATFORM="linux-x64" ;;
      aarch64|arm64) PLATFORM="linux-arm64" ;;
      *) echo "❌ 不支持的 Linux 架构: $ARCH"; exit 1 ;;
    esac
    ;;
  FreeBSD)
    case "$ARCH" in
      amd64|x86_64) PLATFORM="freebsd-x64" ;;
      *) echo "❌ 不支持的 FreeBSD 架构: $ARCH"; exit 1 ;;
    esac
    ;;
  Darwin)
    case "$ARCH" in
      arm64) PLATFORM="macos-arm64" ;;
      x86_64) PLATFORM="macos-x64" ;;
      *) echo "❌ 不支持的 macOS 架构: $ARCH"; exit 1 ;;
    esac
    ;;
  *)
    echo "❌ 不支持的系统: $OS"
    exit 1
    ;;
esac

URL="https://github.com/${REPO}/releases/download/${TAG}/sonovel-beta-${PLATFORM}.tar.gz"
TMP_FILE="/tmp/sonovel-beta-${PLATFORM}.tar.gz"

echo "📥 正在下载 SoNovel Go Beta (${PLATFORM}) ..."
curl -fL "$URL" -o "$TMP_FILE"

BACKUP_CFG=""
if [ -f "$INSTALL_DIR/config.ini" ]; then
  BACKUP_CFG="/tmp/sonovel_go_config_backup.ini"
  cp "$INSTALL_DIR/config.ini" "$BACKUP_CFG"
fi

mkdir -p "$INSTALL_DIR"
tar -xzf "$TMP_FILE" -C "$INSTALL_DIR"
rm -f "$TMP_FILE"

if [ -n "$BACKUP_CFG" ] && [ -f "$BACKUP_CFG" ]; then
  cp "$BACKUP_CFG" "$INSTALL_DIR/config.ini"
  rm -f "$BACKUP_CFG"
fi

chmod +x "$INSTALL_DIR/sonovel" "$INSTALL_DIR/"*.sh 2>/dev/null || true

echo "✅ 安装完成！目录: $INSTALL_DIR"

if [ "$MODE" = "web" ]; then
  cd "$INSTALL_DIR" && bash run-webui.sh --daemon
elif [ "$MODE" = "alwaysdata" ]; then
  echo "📌 AlwaysData / CT8 启动方式："
  echo "  AlwaysData (Custom command): bash $INSTALL_DIR/run-alwaysdata.sh"
  echo "  CT8 / 手动后台运行:          cd $INSTALL_DIR && bash run-webui.sh --daemon"
  echo "  建议通过 SONOVEL_WEB_TOKEN 或 config.ini 设置访问口令！"
else
  cd "$INSTALL_DIR" && bash run-linux.sh
fi
