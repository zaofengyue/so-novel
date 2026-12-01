#!/bin/bash
set -e

cd "$(dirname "$0")" || exit 1
chmod +x ./runtime/bin/java || true

# AlwaysData 自定义服务会通过 IP / PORT 环境变量指定监听地址和端口
export SONOVEL_MODE="web"
export SONOVEL_WEB_HOST="${SONOVEL_WEB_HOST:-${IP:-0.0.0.0}}"
export SONOVEL_WEB_PORT="${SONOVEL_WEB_PORT:-${PORT:-7765}}"

# AlwaysData 免费/入门虚拟机内存较小，默认采用 G1GC 并限制堆内存
JAVA_MEM_OPTS="${JAVA_MEM_OPTS:--XX:+UseG1GC -Xmx256m}"

exec ./runtime/bin/java \
  $JAVA_MEM_OPTS \
  -Dfile.encoding=UTF-8 \
  -Dconfig.file=config.ini \
  -Dmode=web \
  -jar app.jar
