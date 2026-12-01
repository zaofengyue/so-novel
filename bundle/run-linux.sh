#!/bin/bash
set -e
cd "$(dirname "$0")" || exit 1
chmod +x ./sonovel || true
exec ./sonovel -config config.ini -mode tui
