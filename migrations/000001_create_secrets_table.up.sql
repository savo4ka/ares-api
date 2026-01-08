-- Создание таблицы для хранения секретов
-- Секреты шифруются с использованием AES-256-GCM
CREATE TABLE IF NOT EXISTS secrets (
    id VARCHAR(36) PRIMARY KEY,
    encrypted_content TEXT NOT NULL,
    nonce VARCHAR(255) NOT NULL,  -- 12-byte nonce для AES-256-GCM (base64-encoded)
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    accessed_at TIMESTAMP WITH TIME ZONE,
    is_accessed BOOLEAN NOT NULL DEFAULT FALSE
);

-- Создание индекса для поиска по времени истечения (для очистки старых записей)
CREATE INDEX IF NOT EXISTS idx_secrets_expires_at ON secrets(expires_at);

-- Создание индекса для поиска по is_accessed
CREATE INDEX IF NOT EXISTS idx_secrets_is_accessed ON secrets(is_accessed);
