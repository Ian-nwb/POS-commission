# Deploying: Render and MongoDB Atlas

The system runs as three hosted parts:

```
Counter PCs (POS app) ─┐
Back office (browser) ─┼─ HTTPS ─> Render: pos-web ─┬─ /        web app (static files, service worker, posengine.wasm)
                       │                            └─ /api/*   private network ─> Render: pos-api ─> MongoDB Atlas
```

- **Render `pos-web`** serves the web app with Caddy and forwards every `/api/*` request to the API over Render's private network. Browsers only ever talk to the `pos-web` address, so the sign-in cookie stays first-party and no CORS setup is needed.
- **Render `pos-api`** runs the Go API as an always-on Docker service. The API needs a process that keeps running between requests: it delivers internal events (sales to stock, stock to reports) and checks for registers that stopped syncing every five minutes.
- **MongoDB Atlas** holds the data. The API uses multi-document transactions, which every Atlas cluster supports.

Pick the same region for Render and Atlas. For stores in the Philippines that is Singapore on both: Render `singapore` and Atlas on AWS `ap-southeast-1`.

## Before you start

- The repository is on GitHub (or GitLab or Bitbucket) and the `main` branch builds in CI.
- Accounts on MongoDB Atlas and Render.
- Plans for production use by a business:
  - **Render Starter or above for `pos-api`.** `pos-web` runs on the free plan by default; it only serves files and forwards `/api`, but it sleeps after 15 idle minutes and the next page load then takes about a minute. Move it to Starter for store use. The free plan sleeps after a few idle minutes. That stops event delivery, and the first request after a pause then takes about a minute.
  - **Atlas M10 or above**, for continuous backups and point-in-time restore. The free M0 cluster is fine for a trial; Flex is fine for a pilot, with daily snapshots.

## 1. MongoDB Atlas

1. Create a project, for example `pos`.
2. Create a cluster: provider AWS, region Singapore (`ap-southeast-1`), tier as above. Give it a name such as `pos-prod`.
3. **Database Access** → Add database user. Use password authentication, user `pos-api`, a generated password, and the built-in role "Read and write to any database". You can narrow that later to `readWrite` on the `posapp` database. Keep the password for step 2.3.
4. **Network Access** → Add IP address. Leave this until you have Render's outbound addresses (step 2.4). For now, add only your own IP if you want to connect from your PC.
5. **Connect** → Drivers. Copy the connection string and put the user's password into it:

   ```
   mongodb+srv://pos-api:<password>@pos-prod.xxxxx.mongodb.net/?retryWrites=true&w=majority&appName=pos-api
   ```

   If the password has characters like `@ : / ? # %`, URL-encode them, or generate one without them.
6. **Backup** (M10 and above): turn on Continuous Cloud Backup. Then test a restore once, into a separate cluster, before going live.

You don't need to create the database or its collections. The API creates its indexes and default data on first start.

## 2. Render (API and web app)

The repository has two Render Blueprints at its root. `render.starter.yaml` is for store use and is described here; `render.yaml` is a free trial version (see the end of this section). Both define two services:

- `pos-api` builds `infra/docker/api.Dockerfile`, the Go API.
- `pos-web` builds `infra/docker/web.Dockerfile`: it compiles the shared pricing engine in `apps/posengine` to WebAssembly, builds the web app, and serves it with Caddy (`infra/caddy/Caddyfile`). Its `API_UPSTREAM` variable is filled in by the Blueprint with `pos-api`'s private address.

1. In Render: **New** → **Blueprint**, connect the repository, choose the `main` branch, and set **Blueprint Path** to `render.starter.yaml`. Render proposes two web services, `pos-api` and `pos-web`.
2. Check the plans (`pos-api` Starter or above, `pos-web` Free or Starter) and the region (Singapore) of both.
3. Fill in the variables marked as needing a value:

   | Variable | Value |
   |---|---|
   | `MONGO_URI` | the Atlas connection string from step 1.5 |
   | `BOOTSTRAP_OWNER_USERNAME` | the first Owner's username, e.g. `owner` |
   | `BOOTSTRAP_OWNER_PASSWORD` | at least 10 characters; change it after the first sign-in |
   | `BOOTSTRAP_OWNER_NAME` | the Owner's display name |

   These are already set by the Blueprint:
   - `JWT_SECRET` is generated. Don't change it later: a new value signs everyone out.
   - `APP_ENV=production` turns on secure cookies and JSON logs.
   - `MONGO_DB=posapp`, `DEFAULT_CURRENCY=PHP`, `DEFAULT_TIMEZONE=Asia/Manila`.

   Optional: `ENABLED_MODULES`, a comma-separated list such as `org,iam,catalog,sales,possync`. Leave it empty for everything.
4. Apply. The first deploy fails to start until Atlas allows Render's addresses. On the service's page (not the workspace home), open **Connect** → **Outbound**, copy the outbound IP ranges, and add each one in Atlas under **Network Access**. These ranges are shared by everyone in the region and can change. If the API suddenly can't reach Atlas, check them again. For fixed addresses, buy Render's dedicated IPs under Networking → Dedicated IPs.
5. Redeploy `pos-api` (**Manual Deploy** → **Deploy latest commit**). The log should end with `api listening`.
6. Open the `pos-web` address, for example `https://pos-web.onrender.com/healthz`; it answers `ok`, which shows the web service reaches the API. Then open `https://pos-web.onrender.com`, sign in with the bootstrap Owner, and change the Owner's password under the account menu.

Always use the `pos-web` address. The `pos-api` address works for health checks, but signing in there doesn't carry over to the app.

To use your own domain, for example `pos.yourcompany.com`, add it to `pos-web` under **Settings** → **Custom Domains** and follow the DNS instructions. HTTPS is automatic. The POS needs HTTPS: offline storage and the service worker only work on secure origins.

Render deploys each service again on every push to `main` that changes its files: `apps/api` for `pos-api`, `apps/web` and `infra/caddy` for `pos-web`, and `apps/posengine` for both. Pushes that only touch other files are skipped.

### Trial on Render's free plan

`render.yaml`, the Blueprint Render uses by default, puts both services on the free plan, so no payment method is needed. Free services can't receive private network traffic, so there `pos-web` reaches the API through its public address:

1. Create the Blueprint from `main` and leave **Blueprint Path** empty. Enter any value for `API_UPSTREAM` for now.
2. Once `pos-api` exists, copy its address from its page (for example `https://pos-api-xxxx.onrender.com`), set it as `API_UPSTREAM` on `pos-web`, and save. `pos-web` redeploys.

Both services sleep after 15 idle minutes. The event worker and the register checks pause until the next request, which then takes a minute or two. Fine for a demo, not for a store.

## 3. First setup in the app

Follow [the owner guide](guides/owner.md):

1. Settings: company, branches, registers, payment methods, tax rates, discount types.
2. Users and roles.
3. Products and prices.
4. Opening stock.
5. Each branch's checklist under Settings → Branch setup.
6. Counter PCs: see [the counter PC setup guide](guides/counter-pc-setup.md).

Once the Owner has signed in, the bootstrap variables do nothing more; they only create the first Owner when none exists. You can delete `BOOTSTRAP_OWNER_PASSWORD` from Render then.

## Updating

- Deploy outside store hours when you can. Registers keep selling while the API restarts, because they work offline and sync afterwards.
- A new web version reaches each register only after its shift closes and everything has synced, so registers can run the previous version for a while. **The API must keep accepting records from the previous POS version.** Never remove or rename a field that registers send in the same release.
- When a release changes how reports are calculated, rebuild them once (below).

### Rebuilding the reports

The report tables are built from sale, void and return events. After a release that changes them, or when moving an existing database to this version, rebuild them from your PC:

1. In Atlas, add your PC's IP under **Network Access**. Remove it afterwards.
2. From the repository, with Go installed:

   ```sh
   cd apps/api
   MONGO_URI='<the Atlas connection string>' MONGO_DB=posapp \
   JWT_SECRET='any-value-at-least-32-characters-long-xxxx' \
   go run ./cmd/server rebuild-reports
   ```

   It prints `reports rebuilt` with the number of sales and returns, then exits. This command doesn't use `JWT_SECRET`, but the server won't start without one, so any long value works here. It's safe to run while the stores are trading.

## Troubleshooting

| Symptom | Cause and fix |
|---|---|
| Render log: `mongo ping: ... server selection timeout` | Atlas doesn't allow Render's outbound IPs (step 2.4), or the cluster is paused. |
| Render log: `mongo ping: ... authentication failed` | Wrong user or password in `MONGO_URI`, or the password needs URL-encoding. |
| Render log: `JWT_SECRET must be set` | The variable was removed; set a random value of at least 32 characters. |
| The app loads but every API call fails with 502 | `pos-api` is down or deploying, or `pos-web` was created outside the Blueprint and has no `API_UPSTREAM`. Set it to `pos-api`'s internal address (its **Connect** → **Internal** tab), e.g. `pos-api:10000`. |
| Signed out after every page load | You opened the `pos-api` address directly. Always use the `pos-web` address: the sign-in cookie belongs to it. |
| Importing an emergency export fails with "too large" | Uploads are limited to 4 MB. Export again from the register more often, so each file stays small. |

## Optional: a staging copy

Use a second Atlas cluster or database (`MONGO_DB=pos_staging`) and a second Blueprint in Render from a `staging` branch, with the service names in its `render.yaml` changed (for example `pos-api-staging` and `pos-web-staging`, and the `fromService` name to match).

## Alternative: the web app on Vercel

Instead of `pos-web`, the web app can run on Vercel (a paid Pro plan for business use). Remove `pos-web` from `render.yaml`, then:

1. Open `apps/web/vercel.json`. If your Render address isn't `https://pos-api.onrender.com`, change it in both `/api/` and `/healthz` rewrites. Commit and push.
2. In Vercel: **Add New** → **Project**, then import the repository.
3. Set **Root Directory** to `apps/web`. Leave "Include files outside the root directory in the Build Step" switched on: the build compiles `apps/posengine` to WebAssembly.
4. The framework, install command, build command and output folder come from `vercel.json`. No environment variables are needed.
5. Deploy. The build script downloads the Go version named in `apps/posengine/go.mod`, builds `posengine.wasm`, then builds the app.
6. Open the deployment address and sign in. Use your own domain under **Settings** → **Domains**.

Every push to `main` deploys production. Other branches get preview deployments, and those previews also talk to the production API through the same rewrite. Don't use previews for training on live data. For a separate staging setup, see the end of this guide.
