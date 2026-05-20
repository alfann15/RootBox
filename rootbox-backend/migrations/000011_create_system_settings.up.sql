-- System settings: konfigurasi runtime yang bisa diubah admin via UI
CREATE TABLE IF NOT EXISTS system_settings (
    key         VARCHAR(100) PRIMARY KEY,
    value       JSONB NOT NULL,
    description TEXT,
    updated_by  UUID,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_settings_user FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL
);

-- Seed default settings
INSERT INTO system_settings (key, value, description) VALUES
('default_quota', '5368709120', 'Default storage quota per user in bytes (5 GB)'),
('max_file_size', '2147483648', 'Max file size per upload in bytes (2 GB)'),
('trash_retention_days', '30', 'Days to keep file in trash before permanent delete'),
('registration_open', 'true', 'Allow public registration'),
('email_verification_required', 'true', 'Require email verification on register'),
('allowed_file_types', '"*"', 'Allowed file extensions, * for all'),
('maintenance_mode', 'false', 'Enable maintenance mode'),
('app_name', '"RootBox"', 'Application name'),
('app_logo_url', 'null', 'Application logo URL')
ON CONFLICT (key) DO NOTHING;
