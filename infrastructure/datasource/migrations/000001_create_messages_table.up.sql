CREATE TABLE messages (
    id VARCHAR(100) PRIMARY KEY,
    content VARCHAR(160) NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL,
    provider_message_id VARCHAR(100) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP NULL
);

CREATE INDEX idx_messages_pending
ON messages (created_at)
WHERE status = 'pending'
  AND deleted_at IS NULL;

CREATE INDEX idx_messages_sent
ON messages (updated_at DESC)
WHERE status = 'sent'
  AND deleted_at IS NULL;
