CREATE TABLE whatsapp (
    id VARCHAR(36) PRIMARY KEY,
    chat_id VARCHAR(255),
    sender VARCHAR(255),
    message_type TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);