#!/bin/sh
# Builds posengine.wasm and fails if its compressed size (what registers download, once
# per version) grows past the budget.
set -eu
out="${1:-posengine.wasm}"
limit=$((1536 * 1024))
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out" ./cmd/wasm
size=$(gzip -9 -c "$out" | wc -c)
echo "posengine.wasm: $(wc -c < "$out") bytes, $size gzipped (limit $limit)"
[ "$size" -le "$limit" ]
