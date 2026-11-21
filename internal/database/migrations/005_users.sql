-- Users table for HookRelay tenant users.
-- external_auth_id holds the Clerk subject (sub). email is optional and may be
-- populated lazily from a Clerk session claim.

CREATE TABLE users (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_auth_id TEXT NOT NULL UNIQUE,
    email            TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_users_external_auth_id ON users (external_auth_id);

---- create above / drop below ----

DROP TABLE IF EXISTS users;
