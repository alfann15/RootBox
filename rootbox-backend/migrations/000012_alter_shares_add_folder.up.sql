-- Add folder_id column untuk folder sharing (nullable - share bisa file ATAU folder)
ALTER TABLE shares
    ADD COLUMN folder_id UUID,
    ADD CONSTRAINT fk_shares_folder FOREIGN KEY (folder_id) REFERENCES folders(id) ON DELETE CASCADE;

-- Allow file_id to be nullable (folder share has no file_id)
ALTER TABLE shares ALTER COLUMN file_id DROP NOT NULL;

-- Pastikan exactly satu yang ter-set (file_id ATAU folder_id, tidak boleh keduanya null/keduanya isi)
ALTER TABLE shares ADD CONSTRAINT chk_share_target_type CHECK (
    (file_id IS NOT NULL AND folder_id IS NULL) OR
    (file_id IS NULL AND folder_id IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS idx_shares_folder_id ON shares(folder_id);
