-- Move endpoints from user ownership to project ownership.

ALTER TABLE endpoints ADD COLUMN project_id UUID;
UPDATE endpoints SET project_id = NULL;
ALTER TABLE endpoints ALTER COLUMN project_id SET NOT NULL;
ALTER TABLE endpoints ADD CONSTRAINT fk_endpoints_project_id
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE;
ALTER TABLE endpoints DROP COLUMN user_id;

DROP INDEX IF EXISTS idx_endpoints_user_id;
CREATE INDEX idx_endpoints_project_id_created_at ON endpoints (project_id, created_at DESC);

---- create above / drop below ----

-- Best effort down migration. user_id is restored as an empty placeholder column
-- because the original value was dropped by the up migration.
ALTER TABLE endpoints ADD COLUMN user_id TEXT NOT NULL DEFAULT '';
ALTER TABLE endpoints DROP CONSTRAINT IF EXISTS fk_endpoints_project_id;
ALTER TABLE endpoints DROP COLUMN project_id;
DROP INDEX IF EXISTS idx_endpoints_project_id_created_at;
CREATE INDEX IF NOT EXISTS idx_endpoints_user_id ON endpoints (user_id);
