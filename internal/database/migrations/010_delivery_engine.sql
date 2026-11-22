-- Add delivery attempt tracking, retry scheduling and the transactional outbox.

ALTER TABLE deliveries
    ADD COLUMN attempts INT NOT NULL DEFAULT 0,
    ADD COLUMN next_attempt_at TIMESTAMPTZ,
    ADD COLUMN last_response_code INT,
    ADD COLUMN last_error TEXT,
    ADD COLUMN delivered_at TIMESTAMPTZ;

UPDATE deliveries
SET next_attempt_at = created_at
WHERE status IN ('pending', 'retry_scheduled');

CREATE INDEX idx_deliveries_due
    ON deliveries (next_attempt_at)
    WHERE status IN ('pending', 'retry_scheduled');

CREATE TABLE delivery_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    delivery_id UUID NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
    attempt_number INT NOT NULL,
    response_status INT,
    response_body TEXT,
    duration_ms INT NOT NULL,
    error TEXT,
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_delivery_attempts_delivery_number UNIQUE (delivery_id, attempt_number)
);

CREATE INDEX idx_delivery_attempts_delivery_id
    ON delivery_attempts (delivery_id, attempted_at);

CREATE TABLE outbox_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_id UUID NOT NULL,
    message_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    dispatched_at TIMESTAMPTZ,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_outbox_status CHECK (
        status IN ('pending', 'processing', 'dispatched', 'failed')
    )
);

CREATE INDEX idx_outbox_pending_due
    ON outbox_messages (available_at)
    WHERE status = 'pending';

-- Backfill deliveries created before the outbox existed.
INSERT INTO outbox_messages (aggregate_id, message_type, payload, available_at)
SELECT id, 'delivery.requested', jsonb_build_object('delivery_id', id), created_at
FROM deliveries
WHERE status IN ('pending', 'retry_scheduled');

---- create above / drop below ----

DROP TABLE IF EXISTS outbox_messages;
DROP TABLE IF EXISTS delivery_attempts;

DROP INDEX IF EXISTS idx_deliveries_due;

ALTER TABLE deliveries
    DROP COLUMN IF EXISTS delivered_at,
    DROP COLUMN IF EXISTS last_error,
    DROP COLUMN IF EXISTS last_response_code,
    DROP COLUMN IF EXISTS next_attempt_at,
    DROP COLUMN IF EXISTS attempts;
