-- 2FA secret per user (separate table biar bisa di-disable tanpa hapus row user)
CREATE TABLE IF NOT EXISTS user_2fa (
    user_id        UUID PRIMARY KEY,
    secret         VARCHAR(64) NOT NULL,
    enabled        BOOLEAN NOT NULL DEFAULT FALSE,
    backup_codes   JSONB NOT NULL DEFAULT '[]',
    enabled_at     TIMESTAMPTZ,
    last_used_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_2fa_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
