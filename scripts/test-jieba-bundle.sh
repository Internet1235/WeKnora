#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
pkg="$tmp/Lite package"
app="$tmp/WeKnora Lite.app/Contents"
exe="tokenizer$(go env GOEXE)"
mkdir -p "$pkg" "$tmp/work" "$app/MacOS" "$app/Resources"

# Strip the module-cache path so a missing release dictionary cannot pass on the build host.
CGO_ENABLED=1 go test -trimpath -c -o "$pkg/$exe" \
    ./internal/types/jieba_cgo.go ./internal/types/jieba_cgo_test.go
go run ./scripts/copy-jieba-dict "$pkg/jieba_dict"

unset JIEBA_DICT_DIR
cd "$tmp/work"
"$pkg/$exe"

mv "$pkg/jieba_dict" "$app/Resources/"
mkdir "$pkg/jieba_dict"
JIEBA_DICT_DIR="$app/Resources/jieba_dict" "$pkg/$exe"

mv "$pkg/$exe" "$app/MacOS/"
"$app/MacOS/$exe"
