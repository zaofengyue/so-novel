#!/bin/bash
set -e

cd "$(dirname "$0")" || exit 1
chmod +x ./sonovel || true

if [ "${1:-}" = "--daemon" ] || [ "${1:-}" = "-d" ]; then
  mkdir -p logs
  nohup ./sonovel -config config.ini -mode web > logs/webui.log 2>&1 &
  echo $! > sonovel.pid
  echo "✅ SoNovel Go Beta WebUI 已在后台启动 (PID: $(cat sonovel.pid))"
  echo "📄 日志文件: $(pwd)/logs/webui.log"
  echo "🌐 访问地址: http://localhost:${SONOVEL_WEB_PORT:-7765}"
elif [ "${1:-}" = "stop" ]; then
  if [ -f sonovel.pid ]; then
    PID=$(cat sonovel.pid)
    kill "$PID" 2>/dev/null || true
    rm -f sonovel.pid
    echo "🛑 已停止 SoNovel (PID: $PID)"
  else
    echo "未找到 sonovel.pid"
  fi
else
  exec ./sonovel -config config.ini -mode web
fi
