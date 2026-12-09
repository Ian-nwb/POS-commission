// Local schema, applied in order. Never edit a shipped migration: add a new one.
// The register owns sales, voids, returns, shifts and cash movements (kept as the JSON that is
// pushed); everything else is a read-only copy of server data from the change feed.
export const migrations = [
  `
  CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);

  CREATE TABLE products (
    id TEXT PRIMARY KEY, sku TEXT NOT NULL, name TEXT NOT NULL, category_id TEXT, unit TEXT NOT NULL,
    fractional INTEGER NOT NULL, price INTEGER NOT NULL, tax_rate_id TEXT, track_stock INTEGER NOT NULL,
    active INTEGER NOT NULL, search TEXT NOT NULL, updated_at TEXT NOT NULL
  );
  CREATE INDEX products_sku ON products (sku);
  CREATE TABLE barcodes (code TEXT PRIMARY KEY, product_id TEXT NOT NULL);
  CREATE INDEX barcodes_product ON barcodes (product_id);
  CREATE TABLE categories (id TEXT PRIMARY KEY, name TEXT NOT NULL, active INTEGER NOT NULL);
  CREATE TABLE promos (id TEXT PRIMARY KEY, doc TEXT NOT NULL);
  CREATE TABLE stock (product_id TEXT PRIMARY KEY, qty INTEGER NOT NULL, updated_at TEXT NOT NULL);

  -- Records made on this register. doc is the payload pushed to the server.
  CREATE TABLE shifts (id TEXT PRIMARY KEY, status TEXT NOT NULL, opened_at TEXT NOT NULL, doc TEXT NOT NULL);
  CREATE TABLE sales (
    id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, shift_id TEXT NOT NULL, at TEXT NOT NULL,
    status TEXT NOT NULL, total INTEGER NOT NULL, doc TEXT NOT NULL
  );
  CREATE INDEX sales_shift ON sales (shift_id);
  CREATE TABLE returns (id TEXT PRIMARY KEY, sale_id TEXT NOT NULL, shift_id TEXT NOT NULL, doc TEXT NOT NULL);
  CREATE INDEX returns_sale ON returns (sale_id);
  CREATE TABLE cash_movements (id TEXT PRIMARY KEY, shift_id TEXT NOT NULL, doc TEXT NOT NULL);
  CREATE TABLE held (id TEXT PRIMARY KEY, label TEXT NOT NULL, created_at TEXT NOT NULL, doc TEXT NOT NULL);

  -- Append-only queue of records to push, in the order they happened.
  CREATE TABLE outbox (
    seq INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL UNIQUE, type TEXT NOT NULL, payload TEXT NOT NULL,
    created_at TEXT NOT NULL, synced_at TEXT, attempts INTEGER NOT NULL DEFAULT 0, last_error TEXT
  );
  CREATE INDEX outbox_pending ON outbox (synced_at, seq);
  `,
]
