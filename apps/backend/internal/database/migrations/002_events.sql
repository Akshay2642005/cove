CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    idempotency_key TEXT,
    request_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_events_user_id_idempotency_key
    ON events (user_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;
CREATE INDEX idx_events_user_id_created_at ON events (user_id, created_at DESC);
CREATE INDEX idx_events_user_id_event_type_created_at ON events (user_id, event_type, created_at DESC);

---- create above / drop below ----

DROP TABLE IF EXISTS events;
