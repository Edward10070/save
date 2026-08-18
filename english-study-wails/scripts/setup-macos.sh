#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
go mod tidy
(cd frontend && npm install)
echo "Environment ready. Run ./scripts/build-macos.sh"
