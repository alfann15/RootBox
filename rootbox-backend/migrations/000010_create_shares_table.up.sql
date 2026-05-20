-- Shares: file sharing via link (public/private/password/expiry)
CREATE TABLE IF NOT EXISTS shares (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    file_id         UUID NOT NULL,
    user_id         UUID NOT NULL,
    shared_with_id  UUID,
    token           VARCHAR(64) UNIQUE NOT NULL,
    password_hash   VARCHAR(255),
    permission      VARCHAR(20) NOT NULL DEFAULT 'view',
    is_public       BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at      TIMESTAMPTZ,
    view_count      INT NOT NULL DEFAULT 0,
    download_count  INT NOT NULL DEFAULT 0,
    revoked_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_shares_file FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE,
    CONSTRAINT fk_shares_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_shares_shared_with FOREIGN KEY (shared_with_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT chk_share_permission CHECK (permission IN ('view', 'download', 'edit')),
    CONSTRAINT chk_share_target CHECK (
        (is_public = TRUE AND shared_with_id IS NULL) OR
        (is_public = FALSE)
    )
);

CREATE INDEX IF NOT EXISTS idx_shares_file_id ON shares(file_id);
CREATE INDEX IF NOT EXISTS idx_shares_user_id ON shares(user_id);
CREATE INDEX IF NOT EXISTS idx_shares_shared_with_id ON shares(shared_with_id);
CREATE INDEX IF NOT EXISTS idx_shares_token_active ON shares(token) WHERE revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_shares_expires ON shares(expires_at) WHERE expires_at IS NOT NULL;

CREATE TRIGGER trg_shares_updated_at
    BEFORE UPDATE ON shares
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
