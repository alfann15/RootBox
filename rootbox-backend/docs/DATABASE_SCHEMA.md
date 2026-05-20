# RootBox - Database Schema

> **Database**: PostgreSQL 15+
> **Naming Convention**: `snake_case`, plural untuk nama tabel
> **Primary Key**: UUID (`gen_random_uuid()`)
> **Timestamps**: `created_at`, `updated_at` (UTC)

---

## Table of Contents

1. [Entity Relationship Diagram](#entity-relationship-diagram)
2. [Tables](#tables)
3. [Indexes](#indexes)
4. [Triggers & Functions](#triggers--functions)
5. [Initial Data Seed](#initial-data-seed)
6. [Migration Files](#migration-files)

---

## Entity Relationship Diagram

```
┌─────────────────┐
│     users       │
│─────────────────│
│ id (PK)         │◄────────┐
│ username        │         │
│ email           │         │
│ password_hash   │         │
│ full_name       │         │
│ avatar_url      │         │
│ role            │         │
│ status          │         │
│ storage_used    │         │
│ storage_quota   │         │
│ ...             │         │
└─────────────────┘         │
        │                   │
        │ 1:N               │
        ▼                   │
┌─────────────────┐         │
│    folders      │         │
│─────────────────│         │
│ id (PK)         │◄──┐     │
│ user_id (FK)    │   │     │
│ parent_id (FK)  │───┘     │
│ name            │         │
│ path            │         │
│ ...             │         │
└─────────────────┘         │
        │                   │
        │ 1:N               │
        ▼                   │
┌─────────────────┐         │
│     files       │         │
│─────────────────│         │
│ id (PK)         │◄────────┤
│ user_id (FK)    │─────────┘
│ folder_id (FK)  │         │
│ filename        │         │
│ original_name   │         │
│ size            │         │
│ mime_type       │         │
│ checksum        │         │
│ storage_path    │         │
│ thumbnail_path  │         │
│ deleted_at      │         │
│ ...             │         │
└─────────────────┘         │
        │                   │
        │ 1:N               │
        ▼                   │
┌─────────────────┐         │
│     shares      │         │
│─────────────────│         │
│ id (PK)         │         │
│ file_id (FK)    │         │
│ user_id (FK)    │─────────┤  (sharer)
│ shared_with_id  │─────────┘  (recipient, nullable)
│ token           │
│ password_hash   │
│ permission      │
│ is_public       │
│ expires_at      │
│ view_count      │
│ ...             │
└─────────────────┘

┌─────────────────────────┐    ┌──────────────────────────┐
│ password_reset_tokens   │    │  email_verify_tokens     │
│─────────────────────────│    │──────────────────────────│
│ id (PK)                 │    │ id (PK)                  │
│ user_id (FK)            │    │ user_id (FK)             │
│ token                   │    │ token                    │
│ expires_at              │    │ expires_at               │
│ used_at                 │    │ used_at                  │
│ created_at              │    │ created_at               │
└─────────────────────────┘    └──────────────────────────┘

┌─────────────────────────┐    ┌──────────────────────────┐
│   refresh_tokens        │    │      activity_logs       │
│─────────────────────────│    │──────────────────────────│
│ id (PK)                 │    │ id (PK)                  │
│ user_id (FK)            │    │ user_id (FK)             │
│ token_hash              │    │ action                   │
│ device_info             │    │ resource_type            │
│ ip_address              │    │ resource_id              │
│ expires_at              │    │ ip_address               │
│ revoked_at              │    │ user_agent               │
│ created_at              │    │ metadata (JSONB)         │
└─────────────────────────┘    │ created_at               │
                                └──────────────────────────┘

┌─────────────────────────┐    ┌──────────────────────────┐
│     upload_sessions     │    │    system_settings       │
│─────────────────────────│    │──────────────────────────│
│ id (PK)                 │    │ key (PK)                 │
│ user_id (FK)            │    │ value (JSONB)            │
│ filename                │    │ updated_at               │
│ size                    │    └──────────────────────────┘
│ mime_type               │
│ folder_id (FK)          │
│ chunk_size              │
│ total_chunks            │
│ uploaded_chunks (JSONB) │
│ status                  │
│ expires_at              │
└─────────────────────────┘
```

---

## Tables

### 1. `users`

Tabel master untuk semua pengguna sistem.

```sql
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username        VARCHAR(30) UNIQUE NOT NULL,
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    full_name       VARCHAR(100) NOT NULL,
    avatar_url      VARCHAR(500),
    role            VARCHAR(20) NOT NULL DEFAULT 'user',
    status          VARCHAR(20) NOT NULL DEFAULT 'unverified',
    storage_used    BIGINT NOT NULL DEFAULT 0,
    storage_quota   BIGINT NOT NULL DEFAULT 5368709120,  -- 5 GB
    failed_login_count INT NOT NULL DEFAULT 0,
    locked_until    TIMESTAMPTZ,
    last_login_at   TIMESTAMPTZ,
    last_login_ip   VARCHAR(45),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_role CHECK (role IN ('admin', 'user')),
    CONSTRAINT chk_status CHECK (status IN ('unverified', 'active', 'suspended')),
    CONSTRAINT chk_username_format CHECK (username ~ '^[a-z0-9_.]{3,30}$'),
    CONSTRAINT chk_storage_used CHECK (storage_used >= 0),
    CONSTRAINT chk_storage_quota CHECK (storage_quota >= 0)
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_status ON users(status);
CREATE INDEX idx_users_role ON users(role);
```

**Kolom Penting:**
- `role`: `admin` | `user`
- `status`: `unverified` | `active` | `suspended`
- `storage_used`: dalam bytes, di-update saat upload/delete
- `failed_login_count`: untuk brute force protection
- `locked_until`: jika set, account di-lock sampai waktu tersebut

---

### 2. `folders`

Tabel folder hierarki untuk organisasi file.

```sql
CREATE TABLE folders (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL,
    parent_id       UUID,
    name            VARCHAR(255) NOT NULL,
    path            TEXT NOT NULL,                    -- e.g. "/Documents/Work"
    deleted_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_folders_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_folders_parent FOREIGN KEY (parent_id) REFERENCES folders(id) ON DELETE CASCADE,
    CONSTRAINT chk_folder_name CHECK (name !~ '[/\\:*?"<>|]'),
    CONSTRAINT uq_folder_name_per_parent UNIQUE NULLS NOT DISTINCT (user_id, parent_id, name)
);

CREATE INDEX idx_folders_user_id ON folders(user_id);
CREATE INDEX idx_folders_parent_id ON folders(parent_id);
CREATE INDEX idx_folders_user_parent ON folders(user_id, parent_id);
CREATE INDEX idx_folders_deleted_at ON folders(deleted_at) WHERE deleted_at IS NOT NULL;
```

**Notes:**
- `parent_id NULL` → folder berada di root
- `path` di-cache untuk efisiensi (di-update saat rename/move parent)
- Soft delete via `deleted_at`
- Unique constraint mencegah folder dengan nama sama di parent yang sama

---

### 3. `files`

Tabel utama untuk semua file user.

```sql
CREATE TABLE files (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL,
    folder_id       UUID,
    filename        VARCHAR(255) NOT NULL,            -- nama yang ditampilkan
    original_name   VARCHAR(255) NOT NULL,            -- nama asli saat upload
    size            BIGINT NOT NULL,
    mime_type       VARCHAR(100) NOT NULL,
    extension       VARCHAR(20),
    checksum        VARCHAR(64) NOT NULL,             -- SHA-256
    storage_path    TEXT NOT NULL,                    -- relative path di filesystem
    thumbnail_path  TEXT,
    metadata        JSONB DEFAULT '{}',               -- exif, duration, dll
    deleted_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_files_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_files_folder FOREIGN KEY (folder_id) REFERENCES folders(id) ON DELETE SET NULL,
    CONSTRAINT chk_file_size CHECK (size >= 0),
    CONSTRAINT chk_filename CHECK (filename !~ '[/\\:*?"<>|]')
);

CREATE INDEX idx_files_user_id ON files(user_id);
CREATE INDEX idx_files_folder_id ON files(folder_id);
CREATE INDEX idx_files_user_folder ON files(user_id, folder_id);
CREATE INDEX idx_files_deleted_at ON files(deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_files_active ON files(user_id, folder_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_files_mime_type ON files(mime_type);
CREATE INDEX idx_files_filename_trgm ON files USING gin (filename gin_trgm_ops);  -- untuk search
CREATE INDEX idx_files_created_at ON files(created_at DESC);
CREATE INDEX idx_files_checksum ON files(checksum);
```

**Notes:**
- `storage_path`: relative dari `STORAGE_PATH`, contoh: `users/{user_id}/{uuid}.{ext}`
- `metadata` JSONB: simpan EXIF (foto), duration (video), word count (dokumen)
- `idx_files_filename_trgm`: butuh extension `pg_trgm` untuk fuzzy search
- `checksum`: SHA-256, untuk integrity check & deduplication (future)

---

### 4. `shares`

Tabel untuk file sharing.

```sql
CREATE TABLE shares (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    file_id         UUID NOT NULL,
    user_id         UUID NOT NULL,                    -- pemilik (sharer)
    shared_with_id  UUID,                             -- recipient (NULL untuk public)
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
    CONSTRAINT chk_permission CHECK (permission IN ('view', 'download', 'edit')),
    CONSTRAINT chk_share_target CHECK (
        (is_public = TRUE AND shared_with_id IS NULL) OR
        (is_public = FALSE)
    )
);

CREATE INDEX idx_shares_file_id ON shares(file_id);
CREATE INDEX idx_shares_user_id ON shares(user_id);
CREATE INDEX idx_shares_shared_with_id ON shares(shared_with_id);
CREATE UNIQUE INDEX idx_shares_token ON shares(token) WHERE revoked_at IS NULL;
CREATE INDEX idx_shares_expires_at ON shares(expires_at) WHERE expires_at IS NOT NULL;
```

---

### 5. `password_reset_tokens`

```sql
CREATE TABLE password_reset_tokens (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL,
    token_hash      VARCHAR(255) UNIQUE NOT NULL,     -- hash dari token, jangan plain
    expires_at      TIMESTAMPTZ NOT NULL,
    used_at         TIMESTAMPTZ,
    ip_address      VARCHAR(45),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_pwd_reset_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_pwd_reset_user_id ON password_reset_tokens(user_id);
CREATE INDEX idx_pwd_reset_token_hash ON password_reset_tokens(token_hash);
CREATE INDEX idx_pwd_reset_expires ON password_reset_tokens(expires_at);
```

**Notes:**
- Token plain hanya dikirim via email, di DB simpan **hash-nya saja**
- Token expiry: 1 jam (sesuai planning)
- Setelah dipakai, set `used_at` agar tidak bisa dipakai lagi

---

### 6. `email_verification_tokens`

```sql
CREATE TABLE email_verification_tokens (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL,
    email           VARCHAR(255) NOT NULL,            -- email yang akan diverifikasi
    token_hash      VARCHAR(255) UNIQUE NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    verified_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_email_verify_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_email_verify_user_id ON email_verification_tokens(user_id);
CREATE INDEX idx_email_verify_token_hash ON email_verification_tokens(token_hash);
```

**Notes:**
- Token expiry: 24 jam
- Field `email` disimpan terpisah untuk handle case "user ganti email"

---

### 7. `refresh_tokens`

JWT refresh tokens dengan tracking device.

```sql
CREATE TABLE refresh_tokens (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL,
    token_hash      VARCHAR(255) UNIQUE NOT NULL,
    device_info     VARCHAR(500),                     -- user agent
    ip_address      VARCHAR(45),
    expires_at      TIMESTAMPTZ NOT NULL,
    revoked_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_refresh_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_refresh_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_token_hash ON refresh_tokens(token_hash);
CREATE INDEX idx_refresh_expires ON refresh_tokens(expires_at) WHERE revoked_at IS NULL;
```

**Notes:**
- Saat logout: set `revoked_at`
- Saat reset password: revoke semua token user
- Saat refresh dipakai: rotate (revoke yang lama, buat yang baru)

---

### 8. `activity_logs`

Audit trail semua aktivitas penting.

```sql
CREATE TABLE activity_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID,                             -- bisa NULL untuk system action
    action          VARCHAR(50) NOT NULL,             -- e.g. 'user.login', 'file.upload'
    resource_type   VARCHAR(50),                      -- 'file', 'folder', 'user', 'share'
    resource_id     UUID,
    ip_address      VARCHAR(45),
    user_agent      VARCHAR(500),
    metadata        JSONB DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_activity_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_activity_user_id ON activity_logs(user_id);
CREATE INDEX idx_activity_action ON activity_logs(action);
CREATE INDEX idx_activity_resource ON activity_logs(resource_type, resource_id);
CREATE INDEX idx_activity_created_at ON activity_logs(created_at DESC);
```

**Action Naming Convention:**

| Action | Description |
|--------|-------------|
| `user.register` | User registrasi |
| `user.login` | User login |
| `user.logout` | User logout |
| `user.login_failed` | Gagal login |
| `user.password_changed` | Ganti password |
| `user.password_reset_requested` | Request reset |
| `user.password_reset_completed` | Reset selesai |
| `user.profile_updated` | Update profile |
| `user.email_changed` | Ganti email |
| `file.upload` | Upload file |
| `file.download` | Download file |
| `file.delete` | Soft delete |
| `file.permanent_delete` | Permanent delete |
| `file.rename` | Rename |
| `file.move` | Move |
| `file.copy` | Copy |
| `file.restore` | Restore dari trash |
| `folder.create` | Create folder |
| `folder.delete` | Delete folder |
| `share.create` | Create share |
| `share.access` | Akses shared file |
| `share.revoke` | Revoke share |
| `admin.user_created` | Admin create user |
| `admin.user_suspended` | Admin suspend user |
| `admin.user_activated` | Admin activate user |
| `admin.quota_changed` | Admin ubah quota |

---

### 9. `upload_sessions`

Untuk tracking chunked upload (file besar).

```sql
CREATE TABLE upload_sessions (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL,
    folder_id         UUID,
    filename          VARCHAR(255) NOT NULL,
    size              BIGINT NOT NULL,
    mime_type         VARCHAR(100),
    chunk_size        INT NOT NULL,
    total_chunks      INT NOT NULL,
    uploaded_chunks   JSONB NOT NULL DEFAULT '[]',    -- array of chunk numbers
    status            VARCHAR(20) NOT NULL DEFAULT 'pending',
    storage_temp_path TEXT NOT NULL,
    expires_at        TIMESTAMPTZ NOT NULL,
    completed_at      TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_upload_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_upload_folder FOREIGN KEY (folder_id) REFERENCES folders(id) ON DELETE CASCADE,
    CONSTRAINT chk_upload_status CHECK (status IN ('pending', 'uploading', 'completed', 'failed', 'cancelled'))
);

CREATE INDEX idx_upload_user_id ON upload_sessions(user_id);
CREATE INDEX idx_upload_status ON upload_sessions(status);
CREATE INDEX idx_upload_expires ON upload_sessions(expires_at);
```

**Notes:**
- `expires_at`: default 24 jam, session expired akan di-cleanup
- `uploaded_chunks`: JSONB array, contoh `[0, 1, 2, 3, 5]` (chunk 4 belum)
- Cron job hapus session expired & file temp-nya

---

### 10. `system_settings`

Konfigurasi sistem yang bisa diubah admin via UI.

```sql
CREATE TABLE system_settings (
    key             VARCHAR(100) PRIMARY KEY,
    value           JSONB NOT NULL,
    description     TEXT,
    updated_by      UUID,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_settings_user FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL
);
```

**Default Values:**
```sql
INSERT INTO system_settings (key, value, description) VALUES
('default_quota', '5368709120', 'Default storage quota per user in bytes (5 GB)'),
('max_file_size', '2147483648', 'Max file size per upload in bytes (2 GB)'),
('trash_retention_days', '30', 'Days to keep file in trash before permanent delete'),
('registration_open', 'true', 'Allow public registration'),
('email_verification_required', 'true', 'Require email verification on register'),
('allowed_file_types', '"*"', 'Allowed file extensions, * for all'),
('maintenance_mode', 'false', 'Enable maintenance mode'),
('app_name', '"RootBox"', 'Application name'),
('app_logo_url', 'null', 'Application logo URL');
```

---

## Indexes

### PostgreSQL Extensions Required

```sql
-- Untuk UUID generation (built-in di PG 13+)
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Untuk fuzzy search di filename
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
```

### Performance Notes

| Index | Purpose |
|-------|---------|
| `idx_files_active` | Partial index untuk file yang belum dihapus (paling sering query) |
| `idx_files_filename_trgm` | GIN index untuk fuzzy search nama file |
| `idx_users_email`, `idx_users_username` | Login lookup cepat |
| `idx_shares_token` | Public share access lookup |
| `idx_activity_created_at DESC` | Untuk pagination log terbaru |

---

## Triggers & Functions

### 1. Auto-update `updated_at`

```sql
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply ke semua tabel yang punya updated_at
CREATE TRIGGER trg_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_folders_updated_at BEFORE UPDATE ON folders
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_files_updated_at BEFORE UPDATE ON files
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_shares_updated_at BEFORE UPDATE ON shares
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
```

### 2. Update Storage Used

```sql
-- Otomatis update users.storage_used saat file ditambah/dihapus permanent
CREATE OR REPLACE FUNCTION update_user_storage()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE users SET storage_used = storage_used + NEW.size
        WHERE id = NEW.user_id;
    ELSIF TG_OP = 'DELETE' THEN
        UPDATE users SET storage_used = GREATEST(0, storage_used - OLD.size)
        WHERE id = OLD.user_id;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_files_storage_update
    AFTER INSERT OR DELETE ON files
    FOR EACH ROW EXECUTE FUNCTION update_user_storage();
```

> **Note**: Pertimbangkan handle storage update di application layer untuk transaction control yang lebih baik. Trigger ini sebagai fallback.

---

## Initial Data Seed

### Admin Default

```sql
-- Default admin user (password: Admin123!)
-- Ganti password setelah deploy!
INSERT INTO users (
    id, username, email, password_hash, full_name, role, status, storage_quota
) VALUES (
    gen_random_uuid(),
    'admin',
    'admin@rootbox.local',
    '$2a$10$YourBcryptHashHere',  -- bcrypt dari 'Admin123!'
    'Administrator',
    'admin',
    'active',
    107374182400  -- 100 GB untuk admin
);
```

---

## Migration Files

Struktur migration menggunakan `golang-migrate`:

```
migrations/
├── 000001_create_extensions.up.sql
├── 000001_create_extensions.down.sql
├── 000002_create_users_table.up.sql
├── 000002_create_users_table.down.sql
├── 000003_create_folders_table.up.sql
├── 000003_create_folders_table.down.sql
├── 000004_create_files_table.up.sql
├── 000004_create_files_table.down.sql
├── 000005_create_shares_table.up.sql
├── 000005_create_shares_table.down.sql
├── 000006_create_password_reset_tokens.up.sql
├── 000006_create_password_reset_tokens.down.sql
├── 000007_create_email_verify_tokens.up.sql
├── 000007_create_email_verify_tokens.down.sql
├── 000008_create_refresh_tokens.up.sql
├── 000008_create_refresh_tokens.down.sql
├── 000009_create_activity_logs.up.sql
├── 000009_create_activity_logs.down.sql
├── 000010_create_upload_sessions.up.sql
├── 000010_create_upload_sessions.down.sql
├── 000011_create_system_settings.up.sql
├── 000011_create_system_settings.down.sql
├── 000012_create_triggers.up.sql
├── 000012_create_triggers.down.sql
├── 000013_seed_initial_data.up.sql
└── 000013_seed_initial_data.down.sql
```

---

## Common Queries

### Login (email or username)

```sql
SELECT id, username, email, password_hash, role, status, failed_login_count, locked_until
FROM users
WHERE (email = $1 OR username = $1)
LIMIT 1;
```

### Get folder contents

```sql
-- Subfolders
SELECT id, name, created_at,
    (SELECT COUNT(*) FROM files WHERE folder_id = folders.id AND deleted_at IS NULL) as files_count,
    (SELECT COUNT(*) FROM folders f2 WHERE f2.parent_id = folders.id AND f2.deleted_at IS NULL) as subfolders_count
FROM folders
WHERE user_id = $1 AND parent_id IS NOT DISTINCT FROM $2 AND deleted_at IS NULL
ORDER BY name;

-- Files in folder
SELECT id, filename, size, mime_type, thumbnail_path, created_at, updated_at
FROM files
WHERE user_id = $1 AND folder_id IS NOT DISTINCT FROM $2 AND deleted_at IS NULL
ORDER BY filename
LIMIT 20 OFFSET 0;
```

### Search files (fuzzy)

```sql
SELECT id, filename, size, mime_type, folder_id, created_at,
       similarity(filename, $2) AS sim
FROM files
WHERE user_id = $1
  AND deleted_at IS NULL
  AND filename % $2  -- trigram similarity
ORDER BY sim DESC, created_at DESC
LIMIT 50;
```

### Cleanup trash (cron)

```sql
-- Get files yang harus dihapus permanent
SELECT id, user_id, storage_path, size
FROM files
WHERE deleted_at IS NOT NULL
  AND deleted_at < NOW() - INTERVAL '30 days';

-- Setelah hapus file dari disk, hapus dari DB
DELETE FROM files
WHERE deleted_at IS NOT NULL
  AND deleted_at < NOW() - INTERVAL '30 days';
```

### Cleanup expired tokens (cron)

```sql
DELETE FROM password_reset_tokens WHERE expires_at < NOW();
DELETE FROM email_verification_tokens WHERE expires_at < NOW();
DELETE FROM refresh_tokens WHERE expires_at < NOW() OR revoked_at IS NOT NULL;
DELETE FROM upload_sessions WHERE expires_at < NOW() AND status != 'completed';
```

---

## Storage Estimation

Untuk planning kapasitas:

| User Count | Avg Storage/User | Total Storage | DB Size (estimasi) |
|-----------|-----------------|---------------|-------------------|
| 100 | 5 GB | 500 GB | ~500 MB |
| 1,000 | 5 GB | 5 TB | ~5 GB |
| 10,000 | 5 GB | 50 TB | ~50 GB |

**DB size dominan dari:**
- `activity_logs` — bisa besar, pertimbangkan archive/partition setelah 1 tahun
- `files` metadata — sekitar 1-2 KB per file

---

## Security Considerations

1. **Password Storage**: Bcrypt cost factor 10-12
2. **Tokens**: Simpan **hash**, bukan plain (kecuali JWT yang stateless)
3. **PII**: Pertimbangkan encryption at rest untuk `email`, `full_name` (jika regulasi mensyaratkan)
4. **Backup**: Daily backup PostgreSQL + filesystem
5. **Connection**: Pakai SSL/TLS (`sslmode=require` di production)
6. **Connection Pool**: Max 25-50 connections per app instance
