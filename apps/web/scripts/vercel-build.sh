#!/bin/sh
# Build on Vercel. The POS needs the pricing engine compiled to WebAssembly, and Vercel's build
# image has no Go, so the version named in apps/posengine/go.mod is downloaded first.
set -eu
cd "$(dirname "$0")/.."
if ! command -v go >/dev/null 2>&1; then
  version=$(awk '/^go /{print $2}' ../posengine/go.mod)
  arch=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
  curl -fsSL "https://go.dev/dl/go${version}.linux-${arch}.tar.gz" | tar -xz -C /tmp
  export PATH="/tmp/go/bin:$PATH"
fi
npm run wasm
npm run build
