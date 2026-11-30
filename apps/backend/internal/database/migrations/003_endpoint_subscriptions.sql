CREATE TABLE endpoint_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    endpoint_id UUID NOT NULL REFERENCES endpoints (id) ON DELETE CASCADE,
    event_type TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_endpoint_subscriptions_endpoint_event_type UNIQUE (endpoint_id, event_type)
);

CREATE INDEX idx_endpoint_subscriptions_endpoint_id ON endpoint_subscriptions (endpoint_id);
CREATE INDEX idx_endpoint_subscriptions_event_type ON endpoint_subscriptions (event_type);

---- create above / drop below ----

DROP TABLE IF EXISTS endpoint_subscriptions;
