#!/bin/bash
set -e

cd "$(dirname "$0")" || exit 1
chmod +x ./runtime/bin/java || true

[ -f ./runtime/bin/java ] || { echo "未找到 ./runtime/bin/java"; exit 1; }
[ -f app.jar ] || { echo "未找到 app.jar"; exit 1; }
[ -f config.ini ] || { echo "未找到 config.ini"; exit 1; }

JAVA_MEM_OPTS="${JAVA_MEM_OPTS:--XX:+UseG1GC -Xmx512m}"
CMD=(./runtime/bin/java $JAVA_MEM_OPTS -Dfile.encoding=UTF-8 -Dconfig.file=config.ini -Dmode=web -jar app.jar)

if [ "${1:-}" = "--daemon" ] || [ "${1:-}" = "-d" ]; then
  mkdir -p logs
  nohup "${CMD[@]}" > logs/webui.log 2>&1 &
  echo $! > sonovel.pid
  echo "✅ SoNovel WebUI 已在后台启动 (PID: $(cat sonovel.pid))"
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
  exec "${CMD[@]}"
fi
