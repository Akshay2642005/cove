-- Add indexes for the overview read model range scans.

CREATE INDEX IF NOT EXISTS idx_deliveries_created_at
    ON deliveries (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_delivery_attempts_attempted_at
    ON delivery_attempts (attempted_at DESC);

---- create above / drop below ----

DROP INDEX IF EXISTS idx_delivery_attempts_attempted_at;

DROP INDEX IF EXISTS idx_deliveries_created_at;
