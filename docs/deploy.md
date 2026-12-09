# Deploying: MongoDB Atlas, Render and Vercel

The system runs as three hosted parts:

```
Counter PCs (POS app) ─┐
Back office (browser) ─┼─ HTTPS ─> Vercel ─┬─ /        web app (static files, service worker, posengine.wasm)
                       │                   └─ /api/*   proxied to ─> Render: Go API ─> MongoDB Atlas
```

- **Vercel** serves the web app and forwards every `/api/*` request to the API. Browsers only ever talk to the Vercel address, so the sign-in cookie stays first-party and no CORS setup is needed.
- **Render** runs the Go API as an always-on Docker service. The API needs a process that keeps running between requests: it delivers internal events (sales to stock, stock to reports) and checks for registers that stopped syncing every five minutes.
- **MongoDB Atlas** holds the data. The API uses multi-document transactions, which every Atlas cluster supports.

Pick the same region for Render and Atlas. For stores in the Philippines that is Singapore on both: Render `singapore` and Atlas on AWS `ap-southeast-1`.

## Before you start

- The repository is on GitHub (or GitLab or Bitbucket) and the `main` branch builds in CI.
- Accounts on MongoDB Atlas, Render and Vercel.
- Plans for production use by a business:
  - **Vercel Pro.** The free Hobby plan is for personal, non-commercial use.
  - **Render Starter or above.** The free plan sleeps after a few idle minutes. That stops event delivery, and the first request after a pause then takes about a minute.
  - **Atlas M10 or above**, for continuous backups and point-in-time restore. The free M0 cluster is fine for a trial; Flex is fine for a pilot, with daily snapshots.

## 1. MongoDB Atlas

1. Create a project, for example `pos`.
2. Create a cluster: provider AWS, region Singapore (`ap-southeast-1`), tier as above. Give it a name such as `pos-prod`.
3. **Database Access** → Add database user. Use password authentication, user `pos-api`, a generated password, and the built-in role "Read and write to any database". You can narrow that later to `readWrite` on the `pos` database. Keep the password for step 2.3.
4. **Network Access** → Add IP address. Leave this until you have Render's outbound addresses (step 2.4). For now, add only your own IP if you want to connect from your PC.
5. **Connect** → Drivers. Copy the connection string and put the user's password into it:

   ```
   mongodb+srv://pos-api:<password>@pos-prod.xxxxx.mongodb.net/?retryWrites=true&w=majority&appName=pos-api
   ```

   If the password has characters like `@ : / ? # %`, URL-encode them, or generate one without them.
6. **Backup** (M10 and above): turn on Continuous Cloud Backup. Then test a restore once, into a separate cluster, before going live.

You don't need to create the database or its collections. The API creates its indexes and default data on first start.

## 2. Render (API)

The repository has a Render Blueprint, `render.yaml`, at its root. It builds `infra/docker/api.Dockerfile`, which also compiles the shared pricing engine in `apps/posengine`.

1. In Render: **New** → **Blueprint**, connect the repository, and choose the `main` branch. Render reads `render.yaml` and proposes one web service, `pos-api`.
2. Check the plan (Starter or above) and the region (Singapore).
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
   - `MONGO_DB=pos`, `DEFAULT_CURRENCY=PHP`, `DEFAULT_TIMEZONE=Asia/Manila`.

   Optional: `ENABLED_MODULES`, a comma-separated list such as `org,iam,catalog,sales,possync`. Leave it empty for everything.
4. Apply. The first deploy fails to start until Atlas allows Render's addresses. On the service's page (not the workspace home), open **Connect** → **Outbound**, copy the outbound IP ranges, and add each one in Atlas under **Network Access**. These ranges are shared by everyone in the region and can change. If the API suddenly can't reach Atlas, check them again. For fixed addresses, buy Render's dedicated IPs under Networking → Dedicated IPs.
5. Redeploy (**Manual Deploy** → **Deploy latest commit**). The log should end with `api listening`. Open `https://<service>.onrender.com/healthz`; it answers `ok`.
6. Note the service address, for example `https://pos-api.onrender.com`.

Render deploys again on every push to `main` that changes `apps/api`, `apps/posengine` or the Dockerfile. Pushes that only touch other files are skipped.

## 3. Vercel (web app)

1. Open `apps/web/vercel.json`. If your Render address isn't `https://pos-api.onrender.com`, change it in both `/api/` and `/healthz` rewrites. Commit and push.
2. In Vercel: **Add New** → **Project**, then import the repository.
3. Set **Root Directory** to `apps/web`. Leave "Include files outside the root directory in the Build Step" switched on: the build compiles `apps/posengine` to WebAssembly.
4. The framework, install command, build command and output folder come from `vercel.json`. No environment variables are needed.
5. Deploy. The build script downloads the Go version named in `apps/posengine/go.mod`, builds `posengine.wasm`, then builds the app.
6. Open the deployment address, sign in with the bootstrap Owner, and change the Owner's password under the account menu.

To use your own domain, for example `pos.yourcompany.com`, add it under **Settings** → **Domains** and follow the DNS instructions. HTTPS is automatic. The POS needs HTTPS: offline storage and the service worker only work on secure origins.

Every push to `main` deploys production. Other branches get preview deployments, and those previews also talk to the production API through the same rewrite. Don't use previews for training on live data. For a separate staging setup, see the end of this guide.

## 4. First setup in the app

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
   MONGO_URI='<the Atlas connection string>' MONGO_DB=pos \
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
| The app loads but every API call fails with 502 or 504 | The Render service is down, deploying or sleeping (free plan), or the rewrite address in `vercel.json` is wrong. |
| Signed out after every page load | You opened the Render address directly. Always use the Vercel address: the sign-in cookie belongs to it. |
| Vercel build fails at `npm run wasm` | "Include files outside the root directory" is off, or `go.dev` couldn't be reached. Redeploy. |
| Importing an emergency export fails with "too large" | Uploads are limited to 4 MB. Export again from the register more often, so each file stays small. |

## Optional: a staging copy

Use a second Atlas cluster or database (`MONGO_DB=pos_staging`), a second Render service from the same Blueprint, and a second Vercel project whose `vercel.json` rewrite points at the staging service. Vercel reads one `vercel.json` per project, so keep the staging rewrite on a `staging` branch and deploy that branch as the staging project's production branch.
