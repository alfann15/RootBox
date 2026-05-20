-- Files: metadata untuk file user (file fisik di filesystem)
CREATE TABLE IF NOT EXISTS files (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL,
    folder_id       UUID,
    filename        VARCHAR(255) NOT NULL,
    original_name   VARCHAR(255) NOT NULL,
    size            BIGINT NOT NULL,
    mime_type       VARCHAR(100) NOT NULL,
    extension       VARCHAR(20),
    checksum        VARCHAR(64) NOT NULL,
    storage_path    TEXT NOT NULL,
    thumbnail_path  TEXT,
    metadata        JSONB DEFAULT '{}',
    deleted_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_files_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_files_folder FOREIGN KEY (folder_id) REFERENCES folders(id) ON DELETE SET NULL,
    CONSTRAINT chk_file_size CHECK (size >= 0),
    CONSTRAINT chk_filename CHECK (filename !~ '[/\\:*?"<>|]')
);

CREATE INDEX IF NOT EXISTS idx_files_user_id ON files(user_id);
CREATE INDEX IF NOT EXISTS idx_files_folder_id ON files(folder_id);
CREATE INDEX IF NOT EXISTS idx_files_user_folder ON files(user_id, folder_id);
CREATE INDEX IF NOT EXISTS idx_files_deleted_at ON files(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_files_active ON files(user_id, folder_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_files_mime_type ON files(mime_type);
CREATE INDEX IF NOT EXISTS idx_files_checksum ON files(checksum);
CREATE INDEX IF NOT EXISTS idx_files_created_at ON files(created_at DESC);

-- Trigram index untuk fuzzy search (Phase 4)
CREATE INDEX IF NOT EXISTS idx_files_filename_trgm
    ON files USING gin (filename gin_trgm_ops) WHERE deleted_at IS NULL;

-- Trigger update updated_at
CREATE TRIGGER trg_files_updated_at
    BEFORE UPDATE ON files
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
