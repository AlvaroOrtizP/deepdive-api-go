CREATE TABLE IF NOT EXISTS telegram_sent_messages (
    id BIGSERIAL PRIMARY KEY,
    chat_id VARCHAR(100) NOT NULL,
    message_id BIGINT NOT NULL,
    message_type VARCHAR(50) NOT NULL DEFAULT 'FORECAST'
);