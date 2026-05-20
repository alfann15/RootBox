# RootBox - Development Roadmap

> **Project**: RootBox Cloud Storage
> **Stack**: Go Fiber + PostgreSQL + Filesystem
> **Last Updated**: 2026-05-17

---

## Table of Contents

1. [Overview](#overview)
2. [Milestones Summary](#milestones-summary)
3. [Phase 0: Foundation Setup](#phase-0-foundation-setup)
4. [Phase 1: Core Authentication](#phase-1-core-authentication)
5. [Phase 2: File & Folder Management](#phase-2-file--folder-management)
6. [Phase 3: Sharing & Trash](#phase-3-sharing--trash)
7. [Phase 4: Search & Admin Panel](#phase-4-search--admin-panel)
8. [Phase 5: Polish & Production Ready](#phase-5-polish--production-ready)
9. [Phase 6: Frontend (Optional)](#phase-6-frontend-optional)
10. [Phase 7: v2.0 Features](#phase-7-v20-features)
11. [Risk & Mitigation](#risk--mitigation)
12. [Definition of Done](#definition-of-done)

---

## Overview

RootBox dibangun secara **incremental** dengan pendekatan **MVP-first**. Setiap phase menghasilkan working product yang bisa di-test. Backend selesai dulu, frontend bisa menyusul.

### Estimasi Timeline (Solo Developer)

| Phase | Durasi | Deliverable |
|-------|--------|-------------|
| Phase 0 | 3-5 hari | Project foundation siap |
| Phase 1 | 1-2 minggu | Auth & user management lengkap |
| Phase 2 | 2-3 minggu | File CRUD, upload, download |
| Phase 3 | 1-2 minggu | Sharing & trash |
| Phase 4 | 1-2 minggu | Search & admin panel |
| Phase 5 | 1-2 minggu | Testing, security, deployment |
| **Total Backend MVP** | **~7-12 minggu** | **Backend Production Ready** |
| Phase 6 (Frontend) | 4-6 minggu | UI lengkap |
| Phase 7 (v2) | Ongoing | Advanced features |

> **Note**: Estimasi untuk part-time / solo dev. Full-time bisa lebih cepat 30-50%.

---

## Milestones Summary

```
┌─────────────────────────────────────────────────────────────────┐
│                                                                 │
│  M0: Foundation       ──→  M1: Auth Ready                       │
│         │                       │                               │
│         ▼                       ▼                               │
│  M2: File System      ──→  M3: Sharing & Trash                  │
│         │                       │                               │
│         ▼                       ▼                               │
│  M4: Admin & Search   ──→  M5: Production v1.0  🎉              │
│         │                       │                               │
│         ▼                       ▼                               │
│  M6: Frontend         ──→  M7: v2.0 Features                    │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

---

## Phase 0: Foundation Setup

> **Goal**: Project skeleton siap untuk development
> **Duration**: 3-5 hari
> **Deliverable**: Hello world API jalan + CI/CD basic

### Tasks

#### 0.1 Project Initialization
- [ ] `go mod init github.com/yourname/rootbox-backend`
- [ ] Buat folder structure sesuai `TECH_STACK.md`
- [ ] Install dependencies dasar (Fiber, GORM, godotenv, dll)
- [ ] Setup `.gitignore`
- [ ] Setup `.env.example` & `.env`
- [ ] Buat `README.md` dengan instruksi setup

#### 0.2 Configuration & Logger
- [ ] `internal/config/config.go` — load env via viper/godotenv
- [ ] `internal/utils/logger.go` — setup zap/zerolog
- [ ] Validasi required env vars saat startup

#### 0.3 Database Setup
- [ ] Setup `docker-compose.yml` dengan PostgreSQL service
- [ ] `internal/database/connection.go` — koneksi PostgreSQL
- [ ] Install `golang-migrate`
- [ ] Setup migration: extensions (`pgcrypto`, `pg_trgm`)
- [ ] Health check endpoint `GET /health`

#### 0.4 HTTP Server
- [ ] `cmd/server/main.go` — Fiber app initialization
- [ ] Middleware: CORS, recover, logger, request ID
- [ ] Setup graceful shutdown
- [ ] Endpoint `GET /api/v1/health` working

#### 0.5 Development Tools
- [ ] Setup `air` untuk hot reload (`.air.toml`)
- [ ] Setup `Makefile` dengan command:
  - `make run` — run dev server
  - `make build` — build binary
  - `make test` — run tests
  - `make migrate-up` / `make migrate-down`
  - `make migrate-create name=xxx`
  - `make lint`
- [ ] Setup `golangci-lint` config
- [ ] Setup pre-commit hook (optional)

#### 0.6 Storage Setup
- [ ] Buat folder `storage/users/` (gitignored)
- [ ] `pkg/storage/filesystem.go` — abstraction layer untuk file ops
- [ ] Test write/read file dummy

#### 0.7 Git & CI
- [ ] Inisialisasi git repository
- [ ] Buat branch strategy (main, develop, feature/*)
- [ ] (Optional) GitHub Actions: lint + test on push

### ✅ Acceptance Criteria
- [ ] `make run` → server jalan di `localhost:8080`
- [ ] `GET /api/v1/health` return `{"status": "ok"}`
- [ ] Database connection sukses (log "connected to postgres")
- [ ] Migration up & down works
- [ ] Hot reload working (edit file → server auto restart)

---

## Phase 1: Core Authentication

> **Goal**: User bisa register, verify email, login, reset password
> **Duration**: 1-2 minggu
> **Deliverable**: Auth flow lengkap dengan SendGrid

### Tasks

#### 1.1 Database Migration
- [ ] Migration: tabel `users`
- [ ] Migration: tabel `email_verification_tokens`
- [ ] Migration: tabel `password_reset_tokens`
- [ ] Migration: tabel `refresh_tokens`
- [ ] Migration: tabel `activity_logs`

#### 1.2 Models & Repositories
- [ ] `internal/models/user.go`
- [ ] `internal/models/token.go`
- [ ] `internal/repositories/user_repository.go`
- [ ] `internal/repositories/token_repository.go`
- [ ] `internal/repositories/activity_repository.go`

#### 1.3 Utils
- [ ] `internal/utils/password.go` — bcrypt hash & verify
- [ ] `internal/utils/jwt.go` — generate & validate JWT
- [ ] `internal/utils/token.go` — random token generator
- [ ] `internal/utils/response.go` — standard JSON response
- [ ] `internal/utils/errors.go` — custom error types

#### 1.4 Validators
- [ ] `internal/validators/auth_validator.go` — register, login, reset
- [ ] Custom validation: username format, password strength

#### 1.5 SendGrid Integration
- [ ] `pkg/mailer/sendgrid.go` — SendGrid client
- [ ] Email templates (HTML + text):
  - Welcome / Email verification
  - Password reset
  - Password changed notification
- [ ] Mailer interface (untuk testing dengan mock)

#### 1.6 Auth Service
- [ ] `internal/services/auth_service.go`:
  - `Register(input)` — buat user + kirim email verifikasi
  - `VerifyEmail(token)` — validate & activate
  - `ResendVerification(email)`
  - `Login(identifier, password)` — handle email atau username
  - `Logout(refreshToken)` — revoke token
  - `RefreshToken(token)` — rotate
  - `ForgotPassword(identifier)` — generate token + email
  - `ResetPassword(token, newPassword)` — validate & update

#### 1.7 Middleware
- [ ] `internal/middleware/auth.go` — JWT validation
- [ ] `internal/middleware/rate_limit.go` — rate limit auth endpoints
- [ ] `internal/middleware/account_status.go` — cek active/suspended

#### 1.8 Handlers
- [ ] `internal/handlers/auth_handler.go`:
  - `POST /api/v1/auth/register`
  - `POST /api/v1/auth/login`
  - `POST /api/v1/auth/logout`
  - `POST /api/v1/auth/refresh`
  - `GET /api/v1/auth/verify-email`
  - `POST /api/v1/auth/resend-verification`
  - `POST /api/v1/auth/forgot-password`
  - `POST /api/v1/auth/reset-password`

#### 1.9 User Profile Handler
- [ ] `internal/handlers/user_handler.go`:
  - `GET /api/v1/users/me`
  - `PATCH /api/v1/users/me`
  - `POST /api/v1/users/me/change-password`
  - `POST /api/v1/users/me/avatar`
  - `GET /api/v1/users/me/storage`
  - `GET /api/v1/users/me/activity`

#### 1.10 Routes Setup
- [ ] `internal/routes/routes.go` — register semua routes
- [ ] Group routes: `/api/v1/auth`, `/api/v1/users`

#### 1.11 Tests
- [ ] Unit test: password utils, jwt utils, validators
- [ ] Integration test: register → verify → login flow
- [ ] Integration test: forgot → reset password flow
- [ ] Integration test: failed login lockout
- [ ] Mock SendGrid untuk test

### ✅ Acceptance Criteria
- [ ] User bisa register, dapat email verifikasi
- [ ] User bisa login pakai email **atau** username
- [ ] User bisa logout (refresh token revoked)
- [ ] User bisa request reset password & dapat email link
- [ ] User bisa reset password dengan token
- [ ] 5x gagal login → account locked 15 menit
- [ ] JWT middleware reject request tanpa token / token expired
- [ ] Activity log tercatat untuk semua action auth

---

## Phase 2: File & Folder Management

> **Goal**: User bisa upload, download, manage file & folder
> **Duration**: 2-3 minggu
> **Deliverable**: Core file storage functionality

### Tasks

#### 2.1 Database Migration
- [ ] Migration: tabel `folders`
- [ ] Migration: tabel `files`
- [ ] Migration: tabel `upload_sessions`
- [ ] Migration: triggers (updated_at, storage_used)

#### 2.2 Models & Repositories
- [ ] `internal/models/folder.go`
- [ ] `internal/models/file.go`
- [ ] `internal/repositories/folder_repository.go`
- [ ] `internal/repositories/file_repository.go`

#### 2.3 Storage Layer Enhancement
- [ ] `pkg/storage/filesystem.go`:
  - `Save(userID, file) → storagePath`
  - `Read(storagePath) → io.Reader`
  - `Delete(storagePath)`
  - `Move(from, to)`
  - `Copy(from, to)`
  - `GetSize(storagePath)`
- [ ] Path safety check (prevent directory traversal)

#### 2.4 Utility Services
- [ ] `internal/utils/checksum.go` — SHA-256 calculator
- [ ] `internal/utils/mime.go` — detect MIME type
- [ ] `internal/utils/filename.go` — sanitize, conflict resolution

#### 2.5 Folder Service & Handlers
- [ ] `internal/services/folder_service.go`:
  - `Create(userID, name, parentID)`
  - `GetByID(userID, folderID)`
  - `ListContents(userID, folderID)` — subfolders + files
  - `Rename(userID, folderID, newName)`
  - `Move(userID, folderID, newParentID)`
  - `Delete(userID, folderID)` — soft delete recursive
- [ ] `internal/handlers/folder_handler.go`:
  - `POST /api/v1/folders`
  - `GET /api/v1/folders/:id`
  - `GET /api/v1/folders` (list root)
  - `PATCH /api/v1/folders/:id`
  - `POST /api/v1/folders/:id/move`
  - `DELETE /api/v1/folders/:id`

#### 2.6 File Service & Handlers (Basic)
- [ ] `internal/services/file_service.go`:
  - `Upload(userID, file, folderID)` — validate quota, save, insert DB
  - `Download(userID, fileID)` — stream file
  - `Preview(userID, fileID)` — inline view
  - `GetByID(userID, fileID)`
  - `List(userID, folderID, pagination)`
  - `Rename(userID, fileID, newName)`
  - `Move(userID, fileID, newFolderID)`
  - `Copy(userID, fileID, newFolderID, newName)`
  - `Delete(userID, fileID)` — soft delete
- [ ] `internal/handlers/file_handler.go`:
  - `POST /api/v1/files/upload`
  - `GET /api/v1/files`
  - `GET /api/v1/files/:id`
  - `GET /api/v1/files/:id/download`
  - `GET /api/v1/files/:id/preview`
  - `PATCH /api/v1/files/:id`
  - `POST /api/v1/files/:id/move`
  - `POST /api/v1/files/:id/copy`
  - `DELETE /api/v1/files/:id`
  - `POST /api/v1/files/bulk`

#### 2.7 Chunked Upload
- [ ] Service:
  - `InitUpload(userID, metadata)` → upload session
  - `UploadChunk(uploadID, chunkNumber, data)`
  - `CompleteUpload(uploadID)` — merge chunks
  - `CancelUpload(uploadID)` — cleanup
- [ ] Handlers:
  - `POST /api/v1/files/upload/init`
  - `POST /api/v1/files/upload/:id/chunk`
  - `POST /api/v1/files/upload/:id/complete`
  - `DELETE /api/v1/files/upload/:id`

#### 2.8 Thumbnail Generation
- [ ] Background worker untuk generate thumbnail
- [ ] Library: `disintegration/imaging` atau `nfnt/resize`
- [ ] Generate untuk: image, video (frame pertama)
- [ ] Endpoint: `GET /api/v1/files/:id/thumbnail`
- [ ] Sizes: small (128px), medium (256px), large (512px)

#### 2.9 Quota Enforcement
- [ ] Middleware atau check di service: `EnforceQuota(userID, fileSize)`
- [ ] Return 413 jika quota exceeded
- [ ] Update `users.storage_used` saat upload/delete

#### 2.10 Tests
- [ ] Unit test: file service (upload, delete, quota)
- [ ] Unit test: folder service (create, move, recursive delete)
- [ ] Integration test: upload → list → download → delete
- [ ] Integration test: chunked upload flow
- [ ] Integration test: quota exceeded scenario

### ✅ Acceptance Criteria
- [ ] User bisa upload file (single)
- [ ] User bisa upload file besar (chunked)
- [ ] User bisa download file
- [ ] User bisa preview file (image, PDF, video streaming)
- [ ] User bisa create, rename, move, delete folder
- [ ] User bisa move/copy file antar folder
- [ ] Thumbnail otomatis di-generate untuk image
- [ ] Quota enforced (gak bisa upload kalau penuh)
- [ ] Storage_used otomatis terupdate

---

## Phase 3: Sharing & Trash

> **Goal**: User bisa share file & manage trash
> **Duration**: 1-2 minggu

### Tasks

#### 3.1 Database Migration
- [ ] Migration: tabel `shares`

#### 3.2 Models & Repositories
- [ ] `internal/models/share.go`
- [ ] `internal/repositories/share_repository.go`

#### 3.3 Share Service & Handlers
- [ ] `internal/services/share_service.go`:
  - `Create(userID, fileID, options)`
  - `List(userID, pagination)`
  - `GetByToken(token)` — public access
  - `VerifyPassword(token, password)`
  - `Update(userID, shareID, options)`
  - `Revoke(userID, shareID)`
  - `IncrementView(shareID)`
  - `IncrementDownload(shareID)`
- [ ] `internal/handlers/share_handler.go`:
  - `POST /api/v1/shares`
  - `GET /api/v1/shares`
  - `PATCH /api/v1/shares/:id`
  - `DELETE /api/v1/shares/:id`
  - `GET /api/v1/s/:token` (public)
  - `POST /api/v1/s/:token/verify`
  - `GET /api/v1/s/:token/download`

#### 3.4 Trash Service & Handlers
- [ ] `internal/services/trash_service.go`:
  - `List(userID, pagination)` — files dengan deleted_at NOT NULL
  - `Restore(userID, fileID)` — set deleted_at = null
  - `PermanentDelete(userID, fileID)` — delete dari disk + DB
  - `EmptyTrash(userID)` — bulk permanent delete
- [ ] `internal/handlers/trash_handler.go`:
  - `GET /api/v1/trash`
  - `POST /api/v1/trash/:id/restore`
  - `DELETE /api/v1/trash/:id`
  - `DELETE /api/v1/trash`

#### 3.5 Background Jobs (Cron)
- [ ] Setup cron scheduler (e.g. `robfig/cron`)
- [ ] Job: cleanup trash (file > 30 hari) → delete permanently
- [ ] Job: cleanup expired tokens (reset, verification, refresh, upload sessions)
- [ ] Job: cleanup expired shares (optional, atau lazy check)

#### 3.6 Notifikasi Email
- [ ] Email template: "Someone shared a file with you"
- [ ] Trigger saat share dibuat ke internal user

#### 3.7 Tests
- [ ] Unit test: share service (create public, password protected, expiry)
- [ ] Unit test: trash service (restore, permanent delete)
- [ ] Integration test: create share → access → download
- [ ] Integration test: password protected share flow
- [ ] Integration test: expired share returns 410

### ✅ Acceptance Criteria
- [ ] User bisa create share link (public/private)
- [ ] Share dengan password protection works
- [ ] Share dengan expiry date works
- [ ] User bisa revoke share
- [ ] Soft deleted file masuk trash
- [ ] User bisa restore file dari trash
- [ ] User bisa permanent delete dari trash
- [ ] Cron job auto cleanup trash > 30 hari
- [ ] View & download counter share berfungsi

---

## Phase 4: Search & Admin Panel

> **Goal**: Search files & admin management
> **Duration**: 1-2 minggu

### Tasks

#### 4.1 Search Service & Handler
- [ ] `internal/services/search_service.go`:
  - `Search(userID, query, filters, pagination)` — gunakan trigram
  - Filter: type, date range, size range, folder
- [ ] `internal/handlers/search_handler.go`:
  - `GET /api/v1/search`

#### 4.2 Admin Middleware
- [ ] `internal/middleware/admin.go` — cek role = admin
- [ ] Apply ke semua route `/admin/*`

#### 4.3 Database Migration
- [ ] Migration: tabel `system_settings`
- [ ] Seed default settings

#### 4.4 Admin User Management
- [ ] `internal/services/admin_service.go`:
  - `ListUsers(filters, pagination)`
  - `CreateUser(input)` — admin create user
  - `GetUser(userID)`
  - `UpdateUser(userID, input)`
  - `SuspendUser(userID, reason)`
  - `ActivateUser(userID)`
  - `UpdateQuota(userID, quota)`
  - `DeleteUser(userID)` — cascade delete
  - `ResetUserPassword(userID)` — kirim email reset
- [ ] Handlers di `internal/handlers/admin_handler.go`:
  - `GET /api/v1/admin/users`
  - `POST /api/v1/admin/users`
  - `GET /api/v1/admin/users/:id`
  - `PATCH /api/v1/admin/users/:id`
  - `POST /api/v1/admin/users/:id/suspend`
  - `POST /api/v1/admin/users/:id/activate`
  - `PATCH /api/v1/admin/users/:id/quota`
  - `DELETE /api/v1/admin/users/:id`
  - `POST /api/v1/admin/users/:id/reset-password`

#### 4.5 Admin Analytics
- [ ] Service: `GetAnalytics()`:
  - User stats (total, active, unverified, suspended, new this month)
  - Storage stats (total used, total quota, files count, folders count)
  - Activity stats (logins today, uploads today, downloads today)
- [ ] Handler: `GET /api/v1/admin/analytics`

#### 4.6 Admin Activity Log
- [ ] Service: `GetActivityLog(filters, pagination)`
- [ ] Handler: `GET /api/v1/admin/activity-log`

#### 4.7 Admin System Settings
- [ ] Service: `GetSettings()`, `UpdateSettings(updates)`
- [ ] Handler: 
  - `GET /api/v1/admin/settings`
  - `PATCH /api/v1/admin/settings`
- [ ] Settings cache di memory (refresh on update)

#### 4.8 Tests
- [ ] Integration test: admin can list/suspend/activate users
- [ ] Integration test: non-admin gets 403 on admin routes
- [ ] Integration test: search returns relevant results
- [ ] Integration test: settings update affects behavior

### ✅ Acceptance Criteria
- [ ] User bisa search file by name dengan fuzzy match
- [ ] Filter by type, date, size works
- [ ] Admin bisa CRUD user
- [ ] Admin bisa suspend/activate user
- [ ] Admin bisa update quota user
- [ ] Admin bisa lihat analytics dashboard
- [ ] Admin bisa lihat activity log semua user
- [ ] Admin bisa update system settings
- [ ] Non-admin user dapat 403 saat akses admin endpoint

---

## Phase 5: Polish & Production Ready

> **Goal**: Aplikasi siap deploy ke production
> **Duration**: 1-2 minggu

### Tasks

#### 5.1 Security Hardening
- [ ] Audit: semua endpoint di-protect dengan middleware yang benar
- [ ] CSRF protection (jika perlu, tergantung frontend)
- [ ] Security headers (Helmet equivalent: `secfetch`, CSP, HSTS)
- [ ] Input sanitization audit
- [ ] SQL injection check (pakai parameterized queries)
- [ ] Path traversal check (storage path)
- [ ] File type validation (magic bytes, bukan cuma extension)
- [ ] Virus scan integration (optional: ClamAV)

#### 5.2 Performance
- [ ] Database query optimization (EXPLAIN ANALYZE)
- [ ] Add missing indexes
- [ ] Connection pooling tuning
- [ ] HTTP timeout tuning
- [ ] File streaming (don't load full file to memory)
- [ ] Implement HTTP caching headers (Cache-Control, ETag)
- [ ] Rate limit tuning

#### 5.3 Logging & Monitoring
- [ ] Structured logging untuk semua handler
- [ ] Error tracking (Sentry integration optional)
- [ ] Metrics endpoint `/metrics` (Prometheus format)
- [ ] Health check yang cek DB, storage, dependencies

#### 5.4 API Documentation
- [ ] Swagger/OpenAPI annotations di handlers
- [ ] Generate Swagger UI
- [ ] Endpoint `/docs` untuk akses Swagger UI
- [ ] Postman collection export

#### 5.5 Testing & Quality
- [ ] Unit test coverage > 70%
- [ ] Integration test untuk semua flow utama
- [ ] Load testing (k6 / vegeta) untuk endpoint heavy:
  - Login
  - File upload
  - File list
  - Search
- [ ] Fix linter warnings

#### 5.6 DevOps
- [ ] Production `Dockerfile` (multi-stage build)
- [ ] `docker-compose.prod.yml`
- [ ] Nginx/Caddy config (HTTPS, reverse proxy, gzip)
- [ ] Database backup script (cron `pg_dump`)
- [ ] Filesystem backup script (rsync ke remote)
- [ ] Setup SSL/TLS (Let's Encrypt via Caddy/Certbot)
- [ ] Environment validation script
- [ ] Deployment script / CI/CD pipeline

#### 5.7 Documentation
- [ ] `README.md` lengkap (setup, run, deploy)
- [ ] `CONTRIBUTING.md` (jika open source)
- [ ] `DEPLOYMENT.md` (panduan production deploy)
- [ ] `BACKUP_RESTORE.md`
- [ ] Update API_SPEC.md dengan perubahan terakhir

#### 5.8 Final QA
- [ ] Manual end-to-end testing
- [ ] Test di staging environment
- [ ] Penetration testing dasar (OWASP top 10)
- [ ] Performance benchmark

### ✅ Acceptance Criteria — v1.0 Release
- [ ] Semua fitur Phase 1-4 berfungsi tanpa bug major
- [ ] Test coverage memadai
- [ ] Dokumentasi lengkap
- [ ] Bisa di-deploy via `docker-compose up`
- [ ] HTTPS aktif
- [ ] Backup strategy documented & tested
- [ ] Performance memenuhi target (mis. login < 200ms, upload 100MB < 10s)

🎉 **MILESTONE: v1.0 BACKEND PRODUCTION READY**

---

## Phase 6: Frontend (Optional)

> **Goal**: Web UI untuk user & admin
> **Duration**: 4-6 minggu
> **Stack Pilihan**: React/Next.js, Vue/Nuxt, atau lainnya

### High-Level Tasks

#### 6.1 Setup
- [ ] Choose framework (Next.js 14 + TypeScript recommended)
- [ ] UI library (Tailwind + shadcn/ui, atau Mantine)
- [ ] State management (Zustand / Redux / Pinia)
- [ ] HTTP client (axios / ky / fetch wrapper)
- [ ] Auth state management

#### 6.2 Pages — Public
- [ ] Landing page
- [ ] Register
- [ ] Login
- [ ] Forgot password
- [ ] Reset password
- [ ] Email verification
- [ ] Public share view (`/s/:token`)

#### 6.3 Pages — User Dashboard
- [ ] Dashboard / Home (recent files, storage indicator)
- [ ] My Files (file/folder browser dengan grid & list view)
- [ ] File detail / Preview modal
- [ ] Upload (drag & drop, progress)
- [ ] Search results
- [ ] Trash
- [ ] Shared with me
- [ ] My shares
- [ ] Profile settings
- [ ] Activity log (personal)

#### 6.4 Pages — Admin
- [ ] Admin dashboard (analytics)
- [ ] User management (list, create, edit)
- [ ] Activity log (all users)
- [ ] System settings

#### 6.5 Components
- [ ] File icon by type
- [ ] Upload progress
- [ ] Breadcrumb navigation
- [ ] Context menu (right click)
- [ ] Share dialog
- [ ] Storage indicator
- [ ] Toast notifications

### ✅ Acceptance Criteria
- [ ] Semua flow API bisa diakses via UI
- [ ] Mobile responsive
- [ ] Accessibility (WCAG basic)
- [ ] Loading & error states proper

---

## Phase 7: v2.0 Features

> **Goal**: Advanced features untuk diferensiasi
> **Timeline**: Ongoing setelah v1.0 stabil

### Priority Features

#### 7.1 File Versioning
- Database: tabel `file_versions`
- API: list versions, restore version, delete version
- Auto-create version saat file di-replace

#### 7.2 Two-Factor Authentication (2FA)
- TOTP (Google Authenticator compatible)
- Backup codes
- Database: `user_2fa` table
- API: enable/disable/verify

#### 7.3 WebDAV Support
- Native WebDAV protocol implementation
- Cocok untuk integrasi dengan file manager OS
- Library: `studio-b12/gowebdav` atau custom

#### 7.4 Mobile App
- React Native atau Flutter
- Auto-upload dari camera roll
- Offline support (queue uploads)
- Push notifications

#### 7.5 Desktop Sync Client
- Electron atau native (Go + Wails)
- Watch folder & auto-sync
- Conflict resolution

#### 7.6 Advanced Features
- File comments
- Tags & labels
- File favoriting
- Recently accessed
- Real-time collaborative editing (integrasi OnlyOffice)
- End-to-end encryption (E2EE) per folder
- Photo gallery dengan EXIF, geolocation
- AI features (auto-tagging, OCR, smart search)
- External storage (S3, Google Drive sebagai backend)

#### 7.7 Apps Ecosystem (Long-term)
- Calendar
- Contacts
- Tasks
- Notes
- Chat / Talk

---

## Risk & Mitigation

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|-----------|
| Data loss (file rusak/hilang) | Medium | High | Daily backup + checksum verification |
| Storage penuh | High | High | Quota enforcement + monitoring + alert |
| DDoS / abuse | Medium | Medium | Rate limiting + Cloudflare/WAF |
| Database corruption | Low | High | Daily backup + replication (future) |
| Email tidak terkirim | Medium | Medium | Retry mechanism + fallback (log to admin) |
| File terlalu besar timeout | Medium | Medium | Chunked upload + tuning timeout |
| Brute force login | High | Medium | Rate limit + account lockout (sudah ada) |
| Path traversal attack | Medium | High | Strict path validation |
| Quota race condition | Medium | Medium | Database-level constraint + transaction |

---

## Definition of Done

Untuk setiap task dianggap **DONE** jika:

- [ ] Code ditulis & sesuai code style (passed linter)
- [ ] Unit test ditulis (jika applicable) & passing
- [ ] Manual test sukses untuk happy path & edge cases
- [ ] Error handling proper (no silent failure)
- [ ] Logging proper (info untuk action, error untuk failure)
- [ ] Activity log dicatat (jika applicable)
- [ ] API spec di-update (jika ada perubahan endpoint)
- [ ] Code reviewed (jika tim, atau self-review)
- [ ] Merged ke `develop` branch

---

## Tracking & Progress

### Suggested Tools
- **Issue tracker**: GitHub Issues / GitLab Issues / Linear
- **Project board**: GitHub Projects / Trello
- **Documentation**: Confluence / Notion / `/docs` folder ini
- **API testing**: Postman / Bruno
- **Load testing**: k6 / vegeta

### Progress Indicator
Tandai status setiap phase:
- 🔲 Not Started
- 🟡 In Progress
- ✅ Done
- ⏸️ On Hold
- ❌ Cancelled

### Current Status

| Phase | Status |
|-------|--------|
| Phase 0: Foundation Setup | 🔲 Not Started |
| Phase 1: Core Authentication | 🔲 Not Started |
| Phase 2: File & Folder Management | 🔲 Not Started |
| Phase 3: Sharing & Trash | 🔲 Not Started |
| Phase 4: Search & Admin Panel | 🔲 Not Started |
| Phase 5: Polish & Production Ready | 🔲 Not Started |
| Phase 6: Frontend | 🔲 Not Started |
| Phase 7: v2.0 Features | 🔲 Not Started |

---

## Next Action

**Mulai dari Phase 0:**
1. Initialize Go module
2. Setup folder structure
3. Setup PostgreSQL via Docker
4. Buat health check endpoint

Jika sudah siap, bilang **"mulai phase 0"** dan saya akan setup semuanya.
