ALTER TABLE IF EXISTS payments
    ALTER COLUMN order_id TYPE TEXT USING order_id::text;

ALTER TABLE IF EXISTS payments
    DROP COLUMN IF EXISTS amount;

CREATE TABLE IF NOT EXISTS processed_events (
    event_id TEXT PRIMARY KEY,
    order_id TEXT NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

