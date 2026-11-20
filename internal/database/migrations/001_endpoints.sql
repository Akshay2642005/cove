-- Endpoints table for HookRelay webhook destinations.

CREATE TABLE endpoints (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          TEXT NOT NULL,
    url              TEXT NOT NULL,
    secret_encrypted BYTEA NOT NULL,
    enabled          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_endpoints_user_id ON endpoints (user_id);
CREATE INDEX idx_endpoints_enabled ON endpoints (enabled);

---- create above / drop below ----

DROP TABLE IF EXISTS endpoints;
