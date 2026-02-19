ALTER TABLE IF EXISTS shipments
    ALTER COLUMN order_id TYPE TEXT USING order_id::text;

CREATE TABLE IF NOT EXISTS processed_events (
    event_id TEXT PRIMARY KEY,
    order_id TEXT NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

