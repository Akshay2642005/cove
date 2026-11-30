-- Add delivery management, dead letter and manual replay support.

ALTER TABLE deliveries
    ADD COLUMN replay_of_delivery_id UUID REFERENCES deliveries (id) ON DELETE SET NULL;

ALTER TABLE deliveries
    DROP CONSTRAINT IF EXISTS uq_deliveries_event_endpoint;

CREATE UNIQUE INDEX uq_deliveries_event_endpoint_normal
    ON deliveries (event_id, endpoint_id)
    WHERE replay_of_delivery_id IS NULL;

CREATE INDEX idx_deliveries_project_replay
    ON deliveries (replay_of_delivery_id)
    WHERE replay_of_delivery_id IS NOT NULL;

CREATE TABLE delivery_replays (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_delivery_id UUID NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
    replay_delivery_id UUID NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
    project_id UUID NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    requested_by_user_id UUID REFERENCES users (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_delivery_replays_original
    ON delivery_replays (original_delivery_id, created_at DESC);

CREATE INDEX idx_delivery_replays_project
    ON delivery_replays (project_id, created_at DESC);

ALTER TABLE delivery_attempts
    ADD COLUMN is_replay BOOLEAN NOT NULL DEFAULT false;

---- create above / drop below ----

ALTER TABLE delivery_attempts
    DROP COLUMN IF EXISTS is_replay;

DROP TABLE IF EXISTS delivery_replays;

DROP INDEX IF EXISTS idx_deliveries_project_replay;

DROP INDEX IF EXISTS uq_deliveries_event_endpoint_normal;

ALTER TABLE deliveries
    ADD CONSTRAINT uq_deliveries_event_endpoint UNIQUE (event_id, endpoint_id);

ALTER TABLE deliveries
    DROP COLUMN IF EXISTS replay_of_delivery_id;
