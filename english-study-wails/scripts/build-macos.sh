#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
wails build -clean
mkdir -p release
rm -rf release/EnglishStudy.app
cp -R build/bin/EnglishStudy.app release/EnglishStudy.app
echo "Built: release/EnglishStudy.app"
