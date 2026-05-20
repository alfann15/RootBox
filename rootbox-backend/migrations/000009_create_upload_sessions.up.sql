-- Upload sessions: tracking chunked upload untuk file besar
CREATE TABLE IF NOT EXISTS upload_sessions (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL,
    folder_id         UUID,
    filename          VARCHAR(255) NOT NULL,
    size              BIGINT NOT NULL,
    mime_type         VARCHAR(100),
    chunk_size        INT NOT NULL,
    total_chunks      INT NOT NULL,
    uploaded_chunks   JSONB NOT NULL DEFAULT '[]',
    status            VARCHAR(20) NOT NULL DEFAULT 'pending',
    storage_temp_path TEXT NOT NULL,
    expires_at        TIMESTAMPTZ NOT NULL,
    completed_at      TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_upload_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_upload_folder FOREIGN KEY (folder_id) REFERENCES folders(id) ON DELETE CASCADE,
    CONSTRAINT chk_upload_status CHECK (status IN ('pending', 'uploading', 'completed', 'failed', 'cancelled')),
    CONSTRAINT chk_upload_size CHECK (size >= 0),
    CONSTRAINT chk_upload_chunks CHECK (total_chunks > 0 AND chunk_size > 0)
);

CREATE INDEX IF NOT EXISTS idx_upload_user_id ON upload_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_upload_status ON upload_sessions(status);
CREATE INDEX IF NOT EXISTS idx_upload_expires ON upload_sessions(expires_at);
