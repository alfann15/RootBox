# RootBox - Perencanaan Aplikasi

> **Cloud Storage Application** mirip Nextcloud
> Status: Planning Phase
> Last Updated: 2026-05-17

---

## 1. Ringkasan Project

**RootBox** adalah aplikasi cloud storage self-hosted yang memungkinkan user menyimpan, mengelola, dan berbagi file dengan aman. Mirip seperti Nextcloud / Google Drive / Dropbox.

**Target User:**
- Individu yang ingin punya cloud storage pribadi
- Tim kecil yang butuh kolaborasi file

---

## 2. Fitur Fix v1.0 (MVP)

### 2.1 Autentikasi & User Management

| Fitur | Detail |
|-------|--------|
| Registrasi | Username, email, password, full name |
| Login | Bisa pakai **email ATAU username** + password |
| Logout | Invalidate token / session |
| Reset Password | Via email link (SendGrid), token expiry 1 jam |
| Ganti Password | Perlu password lama |
| Edit Profile | Nama, avatar, email |
| Email Verification | Wajib verifikasi email saat registrasi |

**Role:**
- `admin` — kelola user, lihat analytics, system settings
- `user` — akses storage sendiri

### 2.2 File Management

| Fitur | Detail |
|-------|--------|
| Upload File | Single & multiple, support chunked upload untuk file besar |
| Download File | Single & multiple (zip) |
| Delete File | Soft delete → masuk Trash |
| Rename | File & folder |
| Move & Copy | Antar folder |
| Create Folder | Nested folder support |
| File Preview | Image, PDF, video, text, audio |
| File Info | Size, type, created/modified date, owner |

### 2.3 Storage Management

| Fitur | Detail |
|-------|--------|
| Quota per User | Default ditentukan admin (misal 5 GB) |
| Storage Indicator | Tampilan "5 GB / 10 GB used" |
| File Size Limit | Per upload (misal max 2 GB per file) |

### 2.4 Sharing

| Fitur | Detail |
|-------|--------|
| Share Link Public | Generate link, siapa saja bisa akses |
| Share Link Private | Perlu login untuk akses |
| Password Protection | Optional password untuk shared link |
| Expiry Date | Optional, link otomatis expired |
| Permission Level | View only / Download / Edit |
| Share ke User Internal | Pilih user lain di sistem |
| Revoke Share | Hentikan akses kapan saja |

### 2.5 Trash (Recycle Bin)

| Fitur | Detail |
|-------|--------|
| Soft Delete | File masuk trash, tidak langsung hilang |
| Restore | Kembalikan ke lokasi asal |
| Permanent Delete | Hapus selamanya |
| Auto Cleanup | Otomatis hapus setelah 30 hari |

### 2.6 Search & Filter

| Fitur | Detail |
|-------|--------|
| Search by Name | Filename search |
| Filter by Type | Image, video, document, audio, archive |
| Filter by Date | Created/modified date range |
| Filter by Size | Range file size |
| Sort | Name, size, date, type |

### 2.7 Security

| Fitur | Detail |
|-------|--------|
| Password Hashing | bcrypt / argon2 |
| HTTPS | Wajib di production |
| Rate Limiting | Login attempt, API request |
| Account Lockout | 5x gagal login → lock 15 menit |
| Activity Log | Login, upload, delete, share, dll |
| File Integrity | Checksum (SHA-256) per file |

### 2.8 Notifikasi (Email via SendGrid)

| Trigger | Subject |
|---------|---------|
| Registrasi | "Verify your email" |
| Email Verified | "Welcome to RootBox" |
| Reset Password | "Reset your password" |
| Password Changed | "Your password was changed" |
| File Shared to You | "Someone shared a file with you" |
| Login from New Device | "New login detected" |

### 2.9 Admin Panel

| Fitur | Detail |
|-------|--------|
| User Management | List, create, edit, suspend, delete user |
| Set Quota | Per user atau default global |
| View Analytics | Total user, storage usage, file count |
| Activity Log Viewer | Lihat semua aktivitas sistem |
| System Settings | Default quota, file size limit, email config |

---

## 3. Fitur Phase 2 (Setelah v1.0 Stabil)

- File versioning (history & restore)
- 2FA (TOTP)
- WebDAV support
- Desktop sync client
- Mobile app (Android/iOS)
- File comments
- Tags & labels
- Real-time collaborative editing
- End-to-end encryption

---

## 4. Workflow Detail

### 4.1 Workflow: Registrasi User

```
[User] → Isi form (username, email, password, full name)
   ↓
[Backend] → Validasi:
   - Username unique?
   - Email unique & format valid?
   - Password strength OK? (min 8 char, kombinasi)
   ↓
[Backend] → Hash password (bcrypt)
   ↓
[Backend] → Create user record (status: unverified)
   ↓
[Backend] → Generate verification token (expiry 24 jam)
   ↓
[SendGrid] → Kirim email verifikasi dengan link
   ↓
[User] → Klik link di email
   ↓
[Backend] → Validasi token → set status verified
   ↓
[Backend] → Auto login / redirect ke login page
```

### 4.2 Workflow: Login (Email atau Username)

```
[User] → Input identifier (email/username) + password
   ↓
[Backend] → Cek apakah identifier mengandung "@"
   - Ya → cari by email
   - Tidak → cari by username
   ↓
[Backend] → User ditemukan?
   - Tidak → return error "Invalid credentials"
   ↓
[Backend] → Cek account status:
   - Suspended? → return error "Account suspended"
   - Unverified? → return error "Please verify email"
   - Locked (5x gagal)? → return error "Account locked, try in 15 min"
   ↓
[Backend] → Verify password (bcrypt compare)
   - Gagal → increment failed_login_count, return error
   - Sukses → reset failed_login_count
   ↓
[Backend] → Generate JWT (access token + refresh token)
   ↓
[Backend] → Log activity (login from IP, device)
   ↓
[Backend] → Return tokens + user info
   ↓
[User] → Token disimpan (httpOnly cookie / localStorage)
```

### 4.3 Workflow: Reset Password

```
[User] → Klik "Forgot Password" → input email/username
   ↓
[Backend] → Cari user by email/username
   - Tidak ada → tetap return success (security: jangan bocorkan email exists)
   ↓
[Backend] → Generate reset token (random, expiry 1 jam)
   ↓
[Backend] → Simpan token di DB (table: password_reset_tokens)
   ↓
[SendGrid] → Kirim email berisi link:
   https://rootbox.com/reset-password?token=xxx
   ↓
[User] → Klik link
   ↓
[Frontend] → Tampilkan form input password baru
   ↓
[User] → Submit password baru
   ↓
[Backend] → Validasi:
   - Token valid?
   - Token belum expired?
   - Token belum dipakai?
   - Password strength OK?
   ↓
[Backend] → Hash password baru → update user
   ↓
[Backend] → Mark token as used
   ↓
[Backend] → Invalidate semua session/token user (force re-login)
   ↓
[SendGrid] → Kirim email "Your password was changed"
   ↓
[User] → Redirect ke login page
```

### 4.4 Workflow: Upload File

```
[User] → Pilih file dari device
   ↓
[Frontend] → Cek size file
   - > 100 MB → pakai chunked upload
   - <= 100 MB → upload biasa
   ↓
[Frontend] → POST file ke /api/files/upload (multipart)
   ↓
[Backend] → Auth check (JWT valid?)
   ↓
[Backend] → Cek quota:
   - current_usage + file_size > quota? → return error 413
   ↓
[Backend] → Validasi file:
   - Type allowed?
   - Virus scan (opsional)
   ↓
[Backend] → Generate unique storage path:
   /storage/{user_id}/{uuid}.{ext}
   ↓
[Backend] → Simpan file ke disk/MinIO
   ↓
[Backend] → Hitung SHA-256 checksum
   ↓
[Backend] → Insert ke DB (table: files):
   - id, user_id, folder_id, filename, original_name,
     size, mime_type, checksum, storage_path, created_at
   ↓
[Backend] → Update user storage_used
   ↓
[Backend] → Trigger background job:
   - Generate thumbnail (untuk image/video)
   - Extract metadata
   ↓
[Backend] → Return file info
   ↓
[Frontend] → Tampilkan file di list
```

### 4.5 Workflow: Download File

```
[User] → Klik tombol download
   ↓
[Frontend] → GET /api/files/{id}/download
   ↓
[Backend] → Auth check
   ↓
[Backend] → Cek permission:
   - Owner? → allow
   - Shared user dengan permission download? → allow
   - Public share link? → allow
   - Else → return 403
   ↓
[Backend] → Read file dari storage
   ↓
[Backend] → Set headers:
   - Content-Type: {mime_type}
   - Content-Disposition: attachment; filename="{original_name}"
   ↓
[Backend] → Stream file ke response
   ↓
[Backend] → Log activity (download)
```

### 4.6 Workflow: Share File via Link

```
[User] → Klik "Share" pada file
   ↓
[Frontend] → Tampilkan dialog share:
   - Public / Private
   - Password (optional)
   - Expiry date (optional)
   - Permission: view / download / edit
   ↓
[User] → Submit
   ↓
[Backend] → Generate share token (random, unique)
   ↓
[Backend] → Insert ke table: shares
   - id, file_id, user_id (sharer), token, password_hash,
     expiry_at, permission, is_public, created_at
   ↓
[Backend] → Return shareable URL:
   https://rootbox.com/s/{token}
   ↓
[User] → Copy & share link

---

[Recipient] → Klik link
   ↓
[Frontend] → GET /api/shares/{token}
   ↓
[Backend] → Validasi:
   - Token exists?
   - Tidak expired?
   - Tidak revoked?
   ↓
[Backend] → Ada password?
   - Ya → minta input password → verify
   ↓
[Backend] → Public?
   - Tidak → recipient harus login
   ↓
[Backend] → Return file info (preview/download sesuai permission)
```

### 4.7 Workflow: Delete File (Soft Delete → Trash)

```
[User] → Klik delete file
   ↓
[Backend] → Update file:
   - deleted_at = now()
   - is_deleted = true
   ↓
[Backend] → File TIDAK dihapus dari disk
   ↓
[Backend] → User storage_used TETAP (file masih ada di trash)
   ↓
[User] → File hilang dari list, muncul di Trash

---

[User] di Trash → bisa:
- Restore → set deleted_at = null
- Permanent delete → hapus dari disk + DB

---

[Cron Job] → Jalan setiap hari:
- Cari file dengan deleted_at < (now - 30 days)
- Hapus dari disk
- Hapus dari DB
- Kurangi user storage_used
```

### 4.8 Workflow: Search File

```
[User] → Ketik di search box
   ↓
[Frontend] → Debounce 300ms
   ↓
[Frontend] → GET /api/files/search?q={query}&type={type}&date_from={date}
   ↓
[Backend] → Query DB:
   SELECT * FROM files
   WHERE user_id = {current_user}
     AND deleted_at IS NULL
     AND filename ILIKE '%{query}%'
     AND mime_type LIKE '{type}%' (jika ada filter)
     AND created_at >= {date_from} (jika ada filter)
   ORDER BY created_at DESC
   LIMIT 50
   ↓
[Backend] → Return results
   ↓
[Frontend] → Tampilkan
```

### 4.9 Workflow: Admin - Suspend User

```
[Admin] → Buka admin panel → user list
   ↓
[Admin] → Klik "Suspend" pada user
   ↓
[Backend] → Auth check (role = admin?)
   ↓
[Backend] → Update user:
   - status = 'suspended'
   ↓
[Backend] → Invalidate semua token user tsb
   ↓
[Backend] → Log admin action (audit trail)
   ↓
[SendGrid] → Email ke user "Your account has been suspended"
```

---

## 5. Aturan & Konstanta

| Item | Default Value |
|------|--------------|
| Default user quota | 5 GB |
| Max file size per upload | 2 GB |
| Trash retention | 30 hari |
| Reset password token expiry | 1 jam |
| Email verification token expiry | 24 jam |
| JWT access token expiry | 15 menit |
| JWT refresh token expiry | 7 hari |
| Failed login lockout | 5 attempts → 15 menit |
| Rate limit (general) | 100 req/menit per IP |
| Rate limit (auth) | 5 req/menit per IP |
| Password min length | 8 karakter |
| Username min length | 3 karakter |
| Username max length | 30 karakter |
| Allowed username chars | a-z, 0-9, underscore, dot |

---

## 6. Pertanyaan yang Masih Perlu Dijawab

Sebelum lanjut ke desain database & API, mohon konfirmasi:

### Tech Stack
- [ ] **Backend framework**: Node.js (NestJS / Express), Go, Python (FastAPI / Django), atau lainnya?
- [ ] **Database**: PostgreSQL, MySQL, atau MongoDB?
- [ ] **Storage backend**: Filesystem lokal, MinIO, atau cloud (AWS S3)?
- [ ] **Frontend**: dibuat sekarang juga atau backend dulu? Stack apa? (React/Next.js/Vue)

### Deployment
- [ ] Deploy di mana? (VPS, AWS, on-premise)
- [ ] Estimasi user awal: berapa orang?

### Detail Fitur
- [ ] Default quota per user: 5 GB OK atau berapa?
- [ ] Max file size: 2 GB OK atau berapa?
- [ ] Registrasi: terbuka untuk publik atau hanya admin yang invite?
- [ ] Nama domain (untuk email link, share link): sudah ada?

### Branding
- [ ] Nama tetap **RootBox**?
- [ ] Punya logo / warna brand?

---

## 7. Next Step

Setelah perencanaan ini di-approve & pertanyaan di section 6 dijawab, saya akan buat:

1. **`docs/TECH_STACK.md`** — keputusan teknologi final
2. **`docs/DATABASE_SCHEMA.md`** — ERD & DDL
3. **`docs/API_SPEC.md`** — daftar endpoint REST API
4. **`docs/FOLDER_STRUCTURE.md`** — struktur folder project
5. **`docs/ROADMAP.md`** — milestone & timeline development

Setelah dokumen design selesai, baru kita mulai coding. 🚀
