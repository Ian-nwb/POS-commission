# Build context: repository root. Builds the web app and serves it with Caddy.
FROM golang:1.27-alpine AS wasm
WORKDIR /src/posengine
COPY apps/posengine/ ./
RUN GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o /out/posengine.wasm ./cmd/wasm \
 && cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" /out/

FROM node:22-alpine AS build
WORKDIR /src
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci
COPY apps/web/ ./
COPY --from=wasm /out/ ./public/
RUN npm run build

FROM caddy:2-alpine
COPY infra/caddy/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /src/dist /srv
