#!/bin/bash
set -e

cd "$(dirname "$0")" || exit 1
chmod +x ./sonovel || true

export SONOVEL_MODE="web"
export SONOVEL_WEB_HOST="${SONOVEL_WEB_HOST:-${IP:-0.0.0.0}}"
export SONOVEL_WEB_PORT="${SONOVEL_WEB_PORT:-${PORT:-7765}}"

exec ./sonovel -config config.ini -mode web
