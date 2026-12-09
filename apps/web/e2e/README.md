# End-to-end tests

Browser tests of the register against a real API. They run against a production build, because
offline support (the service worker) only exists there.

## Running

1. Start MongoDB and the API with seed data (see the main README).
2. From `apps/web`:

   ```sh
   npm run wasm                       # once, builds the pricing engine
   npx playwright install chromium    # once
   E2E_OWNER_PASSWORD=... npm run e2e
   ```

   The test builds the app and serves it on port 4173. Set `E2E_BASE_URL` to test an
   already-running build instead, and `E2E_API_URL` if the API is not on `localhost:8080`.

## What it does

`offline-shift.spec.js` sets up a browser as a register, rings sales online, cuts the network,
rings more sales, voids and returns with manager PINs checked offline, closes the browser,
reopens it still offline, sells again, reconnects and does a blind close. It then checks on the
server that the shift reading, stock and cash match exactly and that no sync exceptions were
raised.

Use a development database. Each run creates a register named "Test register" (archiving the
previous one) and the users `e2e.cashier` and `e2e.manager`, and sets their PINs.
