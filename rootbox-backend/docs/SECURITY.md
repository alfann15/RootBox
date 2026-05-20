# Security Guide

> Security features dan best practices untuk RootBox.

---

## Security Features (Built-in)

### Authentication

- **Bcrypt password hashing** (cost factor 12)
- **JWT** dengan expiry pendek (15 menit access, 7 hari refresh)
- **Refresh token rotation** (cegah replay attack)
- **Token disimpan sebagai hash** di DB (plain hanya di email)
- **Brute force protection**: 5x gagal login → lock 15 menit
- **Email verification** wajib sebelum login (configurable)
- **Password strength**: min 8 chars + huruf + angka

### Authorization

- **JWT middleware** validasi setiap request authenticated
- **Role-based access** (admin / user)
- **Resource ownership check** (user hanya bisa akses file sendiri)
- **Admin separation**: admin tidak bisa di-suspend / di-delete oleh admin lain

### Network Security

- **Rate limiting**:
  - Auth endpoints: 5 req/min per IP
  - General API: 100 req/min per user
- **CORS** strict (hanya allow `FRONTEND_URL`)
- **Security headers**:
  - `X-Content-Type-Options: nosniff`
  - `X-Frame-Options: DENY`
  - `X-XSS-Protection: 1; mode=block`
  - `Referrer-Policy: strict-origin-when-cross-origin`
  - `Permissions-Policy: geolocation=(), microphone=(), camera=()`

### Input Validation

- **Struct validation** dengan `go-playground/validator`
- **Path traversal protection** (`../`, absolute paths rejected)
- **Filename sanitization** (reserved chars: `/ \ : * ? " < > |`)
- **SQL injection**: pakai parameterized queries (pgx)
- **MIME detection** dari file content (bukan trust extension)
- **File extension validation** (configurable allowlist)

### File Security

- **SHA-256 checksum** per file (integrity verification)
- **Soft delete** dengan retention 30 hari
- **Unique storage path** (UUID-based, tidak expose original name)
- **Quota enforcement** transactional (cegah race condition)

### Audit Trail

- **Activity log** untuk semua action penting:
  - login, login_failed
  - register, password_changed, password_reset
  - file.upload, file.download, file.delete
  - share.create, share.access
  - admin.user_suspended, dll

---

## Production Hardening

### 1. HTTPS Wajib

Jangan deploy via plain HTTP. Pakai reverse proxy:

```caddy
rootbox.example.com {
    reverse_proxy localhost:8080

    header {
        Strict-Transport-Security "max-age=31536000; includeSubDomains; preload"
    }
}
```

### 2. Strong Secrets

Generate random secrets:

```bash
# JWT_SECRET (min 32 chars)
openssl rand -base64 64

# DB_PASSWORD
openssl rand -base64 32
```

**Jangan pernah** commit secrets ke git. Pakai `.env` (gitignored) atau secret manager.

### 3. Firewall

Hanya buka port yang perlu:

```bash
# Allow SSH, HTTP, HTTPS
ufw allow 22
ufw allow 80
ufw allow 443

# Block direct access ke app port
ufw deny 8080

# Block direct access ke DB
ufw deny 5432

ufw enable
```

Di docker-compose, bind PostgreSQL ke localhost:

```yaml
ports:
  - "127.0.0.1:5432:5432"  # bukan "5432:5432"
```

### 4. Database Security

- Pakai user terpisah (jangan postgres superuser)
- Limit connection: `DB_MAX_OPEN_CONNS=25`
- SSL untuk production: `DB_SSLMODE=require`
- Regular backup terenkripsi
- Monitor slow queries

### 5. File Storage Security

- File disimpan dengan UUID name (bukan original)
- Storage path validation (cegah `../../../etc/passwd`)
- File ownership check sebelum download
- Optional: virus scan via ClamAV

### 6. Email Security

- SendGrid API key di environment variable saja
- Email verification token expiry 24 jam
- Reset password token expiry 1 jam
- Token disimpan sebagai SHA-256 hash (plain hanya di email)
- Silent response untuk forgot password (cegah user enumeration)

### 7. Session Management

- Logout revoke refresh token
- Reset password revoke SEMUA refresh token (force re-login)
- Change password revoke SEMUA refresh token

---

## Common Threats & Mitigations

| Threat | Mitigation |
|--------|-----------|
| **Brute force login** | Rate limit + account lockout 5 attempts |
| **Credential stuffing** | 2FA (Phase 7), strong password policy |
| **Session hijacking** | Short JWT expiry, HTTPS only |
| **CSRF** | SameSite cookies (jika pakai cookie auth), CORS strict |
| **XSS** | Frontend responsibility (escape output), CSP header |
| **SQL injection** | Parameterized queries (pgx default) |
| **Path traversal** | Storage layer validate path, reject `..` |
| **File upload abuse** | MIME detection, extension allowlist, size limit, quota |
| **DOS via large file** | `MAX_FILE_SIZE` limit, chunked upload, timeout |
| **DOS via spam request** | Rate limit per IP/user |
| **Token leakage** | Token disimpan sebagai hash, expiry pendek |
| **Insecure share** | Password protect, expiry, revoke |
| **Privilege escalation** | Role check di middleware admin endpoint |

---

## Reporting Security Issues

Jika menemukan vulnerability, jangan post di public issue. Email langsung ke:

- security@yourdomain.com (atau email maintainer)

Sertakan:
- Deskripsi masalah
- Steps to reproduce
- Impact / severity assessment
- Suggested fix (optional)

---

## Security Checklist

### Saat Deploy

- [ ] HTTPS aktif (Let's Encrypt / Caddy)
- [ ] `JWT_SECRET` random ≥ 32 chars
- [ ] `DB_PASSWORD` random ≥ 16 chars
- [ ] `.env` tidak ter-commit di git
- [ ] PostgreSQL bind ke localhost saja
- [ ] Port 8080 tidak exposed langsung (di belakang reverse proxy)
- [ ] Default admin password sudah diganti
- [ ] Email verification required
- [ ] `registration_open` sesuai kebijakan (true/false)

### Maintenance

- [ ] Update Go dependencies regular (`go get -u && go mod tidy`)
- [ ] Update Docker base image (alpine update)
- [ ] Monitor activity log untuk anomali
- [ ] Backup test restore monthly
- [ ] Review user list (suspend yang inactive)
- [ ] Rotate secrets tiap 6-12 bulan

### Code Review

- [ ] Tidak ada hardcoded secret
- [ ] Semua input divalidasi
- [ ] Error messages tidak bocor info sensitif
- [ ] Logging tidak include password / token plain
- [ ] Test untuk endpoint authorization

---

## Future Security Improvements (Phase 7)

- [ ] **2FA (TOTP)** — Google Authenticator compatible
- [ ] **End-to-end encryption** untuk folder sensitif
- [ ] **Hardware security key** support (WebAuthn)
- [ ] **Audit log export** ke SIEM
- [ ] **WAF integration** (Cloudflare, ModSecurity)
- [ ] **Virus scanning** (ClamAV) saat upload
- [ ] **Content moderation** (NSFW detection)
- [ ] **GeoIP blocking** untuk admin endpoints
- [ ] **IP allowlist** untuk admin actions
- [ ] **Encryption at rest** untuk file (KMS-based)
