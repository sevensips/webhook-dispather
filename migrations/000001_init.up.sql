CREATE TABLE IF NOT EXISTS subscriptions (
    id         SERIAL PRIMARY KEY,
    event_type VARCHAR(100) NOT NULL,
    target_url TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_subscriptions_event_type ON subscriptions(event_type);

CREATE TABLE IF NOT EXISTS deliveries (
    id              SERIAL PRIMARY KEY,
    event_id        UUID NOT NULL,
    subscription_id INTEGER REFERENCES subscriptions(id),
    payload         JSONB,
    status          VARCHAR(20) DEFAULT 'pending', -- pending, delivered, failed
    attempts        INTEGER DEFAULT 0,
    last_attempt_at TIMESTAMP,
    created_at      TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_deliveries_event_id ON deliveries(event_id);
