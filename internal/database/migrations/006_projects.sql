-- Projects belong to a user. Names are unique per user case insensitively.

CREATE TABLE projects (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_projects_user_id ON projects (user_id);
CREATE UNIQUE INDEX uq_projects_user_id_name ON projects (user_id, lower(name));

---- create above / drop below ----

DROP TABLE IF EXISTS projects;
