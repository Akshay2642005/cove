-- Project API keys. Only the SHA 256 hash and a short prefix are stored.
-- Revocation is soft: revoked_at is set, the row stays for audit.

CREATE TABLE api_keys (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    key_hash    TEXT NOT NULL UNIQUE,
    key_prefix  TEXT NOT NULL,
    name        TEXT NOT NULL,
    revoked_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_api_keys_project_id ON api_keys (project_id);
CREATE UNIQUE INDEX uq_api_keys_project_active_name
    ON api_keys (project_id, lower(name))
    WHERE revoked_at IS NULL;

---- create above / drop below ----

DROP TABLE IF EXISTS api_keys;
