CREATE TABLE whatsapp (
    id VARCHAR(36) PRIMARY KEY,
    chat_id VARCHAR(255),
    sender VARCHAR(255),
    origin JSONB NOT NULL DEFAULT '{}'::jsonb,
    origin_id VARCHAR(255),
    peer JSONB NOT NULL DEFAULT '{}'::jsonb,
    peer_id VARCHAR(255),
    is_group BOOLEAN,
    body TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);