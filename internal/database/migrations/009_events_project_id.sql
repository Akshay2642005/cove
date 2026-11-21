-- Move events from user ownership to project ownership.

ALTER TABLE events ADD COLUMN project_id UUID;
UPDATE events SET project_id = NULL;
ALTER TABLE events ALTER COLUMN project_id SET NOT NULL;
ALTER TABLE events ADD CONSTRAINT fk_events_project_id
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE;
ALTER TABLE events DROP COLUMN user_id;

DROP INDEX IF EXISTS idx_events_user_id_idempotency_key;
DROP INDEX IF EXISTS idx_events_user_id_created_at;
DROP INDEX IF EXISTS idx_events_user_id_event_type_created_at;
CREATE UNIQUE INDEX idx_events_project_id_idempotency_key
    ON events (project_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;
CREATE INDEX idx_events_project_id_created_at ON events (project_id, created_at DESC);
CREATE INDEX idx_events_project_id_event_type_created_at ON events (project_id, event_type, created_at DESC);

---- create above / drop below ----

-- Best effort down migration. user_id is restored as an empty placeholder column.
ALTER TABLE events ADD COLUMN user_id TEXT NOT NULL DEFAULT '';
ALTER TABLE events DROP CONSTRAINT IF EXISTS fk_events_project_id;
ALTER TABLE events DROP COLUMN project_id;
DROP INDEX IF EXISTS idx_events_project_id_idempotency_key;
DROP INDEX IF EXISTS idx_events_project_id_created_at;
DROP INDEX IF EXISTS idx_events_project_id_event_type_created_at;
CREATE UNIQUE INDEX IF NOT EXISTS idx_events_user_id_idempotency_key
    ON events (user_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_events_user_id_created_at ON events (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_events_user_id_event_type_created_at ON events (user_id, event_type, created_at DESC);
