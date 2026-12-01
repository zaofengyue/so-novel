#!/bin/bash
set -e

# ==========================================================
# SoNovel 通用 Linux / VPS / AlwaysData 一键安装脚本
# 用法:
#   默认 TUI:       bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/main/bin/linux-install.sh)
#   VPS 后台 WebUI: bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/main/bin/linux-install.sh) --web
#   AlwaysData:     bash <(curl -sSL https://raw.githubusercontent.com/zaofengyue/so-novel/main/bin/linux-install.sh) --alwaysdata
# ==========================================================

REPO="zaofengyue/so-novel"
MODE="tui"
INSTALL_DIR="${INSTALL_DIR:-$HOME/sonovel}"

for arg in "$@"; do
  case "$arg" in
    --web) MODE="web" ;;
    --alwaysdata) MODE="alwaysdata" ;;
    --dir=*) INSTALL_DIR="${arg#*=}" ;;
  esac
done

LATEST=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name":' | head -n1 | cut -d '"' -f4)
if [ -z "$LATEST" ]; then
  echo "❌ 获取最新 Release 版本失败，请确认仓库已有发布的 Release。"
  exit 1
fi
echo "🔖 最新版本：$LATEST"

ARCH=$(uname -m)
case "$ARCH" in
  x86_64) ARCH_TAG="x64" ;;
  aarch64|arm64) ARCH_TAG="arm64" ;;
  *)
    echo "❌ 不支持的架构: $ARCH"
    exit 1
    ;;
esac

URL="https://github.com/${REPO}/releases/download/${LATEST}/sonovel-linux_${ARCH_TAG}.tar.gz"
TMP_FILE="/tmp/sonovel-${ARCH_TAG}.tar.gz"

echo "📥 正在下载 SoNovel (${ARCH_TAG}) ..."
curl -fL "$URL" -o "$TMP_FILE"

BACKUP_CFG=""
if [ -f "$INSTALL_DIR/config.ini" ]; then
  BACKUP_CFG="/tmp/sonovel_config_backup.ini"
  cp "$INSTALL_DIR/config.ini" "$BACKUP_CFG"
fi

rm -rf "$INSTALL_DIR"
mkdir -p "$INSTALL_DIR"
tar -xzf "$TMP_FILE" -C "$INSTALL_DIR" --strip-components=1
rm -f "$TMP_FILE"

if [ -n "$BACKUP_CFG" ] && [ -f "$BACKUP_CFG" ]; then
  cp "$BACKUP_CFG" "$INSTALL_DIR/config.ini"
  rm -f "$BACKUP_CFG"
fi

chmod +x "$INSTALL_DIR"/*.sh "$INSTALL_DIR/runtime/bin/java" 2>/dev/null || true

echo "✅ 安装完成！目录: $INSTALL_DIR"

if [ "$MODE" = "web" ]; then
  cd "$INSTALL_DIR" && bash run-webui.sh --daemon
elif [ "$MODE" = "alwaysdata" ]; then
  echo "📌 AlwaysData 部署提示："
  echo "1) 登录 AlwaysData 后台 -> Web -> Sites -> Add a site -> Type: Custom command"
  echo "2) Command 填写: bash $INSTALL_DIR/run-alwaysdata.sh"
  echo "3) 建议在 AlwaysData 环境变量或 $INSTALL_DIR/config.ini 设置 SONOVEL_WEB_TOKEN 保护面板"
else
  cd "$INSTALL_DIR" && bash run-linux.sh
fi
