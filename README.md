# POS

Point of sale and inventory system for a multi-branch retail business. One web
app covers the back office (catalog, stock, users, settings, reports) and the
checkout counter, which keeps selling through internet outages and syncs when
the connection returns. Will add a desktop application later

## Repository layout

```
apps/
  api/            Go API (Fiber, MongoDB), a modular monolith
    cmd/server/   entry point
    internal/     shared platform: config, database, auth, events, middlewares, utils
    modules/      one folder per business module (iam, org, ...)
  web/            React + Vite web app
docs/             roadmap, deployment and user guides
infra/
  docker/         Dockerfiles and the compose stack
  caddy/          reverse proxy and static file config
  scripts/        developer scripts
```

Each API module keeps its implementation under `internal/` (controllers,
services, repositories, models, dto) and exposes only a small `contract/`
package to other modules. Side effects across modules go through events
stored in a transactional outbox.

## Requirements

- Go 1.27+
- Node 22+
- MongoDB 7 running as a replica set (transactions need it)

## Running locally

```sh
# 1. Database
./infra/scripts/dev-mongo.sh

# 2. API (http://localhost:8080)
cd apps/api
cp .env.example .env          # set JWT_SECRET and BOOTSTRAP_OWNER_PASSWORD
set -a && . ./.env && set +a
go run ./cmd/server

# 3. Web app (http://localhost:5173, proxies /api to the API)
cd apps/web
npm install
npm run dev
```

On an empty database the API creates the first Owner account from the
`BOOTSTRAP_OWNER_*` variables. Sign in with it and change the password under
My account.

## Running with Docker

```sh
cp apps/api/.env.example apps/api/.env   # fill in the secrets, APP_ENV=production
SITE_ADDRESS=pos.example.com docker compose -f infra/docker/compose.yml up -d --build
```

Caddy serves the web app, proxies `/api` to the API, and obtains HTTPS
certificates for `SITE_ADDRESS`. Leave `SITE_ADDRESS` unset to serve plain
HTTP on port 80.

## Hosting

Production runs on Render (web app and API) and MongoDB Atlas. See
[docs/deploy.md](docs/deploy.md). User guides for each role are in
[docs/guides](docs/guides/README.md).

## Tests and checks

```sh
cd apps/api
MONGO_TEST_URI='mongodb://127.0.0.1:27017/?replicaSet=rs0' go test ./...
go vet ./...

cd apps/web
npm run lint
npm test
npm run build
```

`apps/api/archtest` fails the build if a module imports another module's
internals.

## Conventions

- Money is stored as integer minor units (centavos), quantities as integer
  thousandths. No floating point for either.
- Every operational record carries a `branch_id`; requests are scoped to the
  branch in the `X-Branch-ID` header and the user's branch access.
- Lists export to CSV (UTF-8 with BOM, opens cleanly in Excel) and PDF.
