#!/bin/sh
# Builds the pricing engine to WebAssembly for the POS (served from public/).
set -eu
cd "$(dirname "$0")/../../posengine"
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o ../web/public/posengine.wasm ./cmd/wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" ../web/public/wasm_exec.js
