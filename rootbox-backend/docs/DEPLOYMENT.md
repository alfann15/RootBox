# Deployment Guide

> Panduan deploy RootBox ke production.

---

## Prerequisites

- **Linux server** (Ubuntu 22.04 LTS rekomendasi)
- **Docker** & **Docker Compose** v2+
- **Domain** (optional, untuk HTTPS)
- **SendGrid API Key** (untuk email)
- **Reverse proxy** (Caddy / Nginx) untuk HTTPS

---

## Quick Deploy via Docker

### 1. Clone repo

```bash
git clone https://github.com/yourname/rootbox-backend.git
cd rootbox-backend
```

### 2. Konfigurasi `.env`

Copy `.env.example` ke `.env` lalu edit:

```bash
cp .env.example .env
nano .env
```

**Wajib di-set:**

```env
# Database (gunakan password kuat)
DB_USER=rootbox
DB_PASSWORD=GENERATE_RANDOM_32_CHARS_HERE
DB_NAME=rootbox

# JWT secret (generate random 64 chars)
JWT_SECRET=GENERATE_RANDOM_64_CHARS_HERE

# App URL (yang user akses)
APP_URL=https://rootbox.yourdomain.com
FRONTEND_URL=https://app.yourdomain.com

# SendGrid (untuk email)
SENDGRID_API_KEY=SG.xxxxx
MAIL_FROM_EMAIL=noreply@yourdomain.com
```

**Generate random secrets:**

```bash
# Untuk DB_PASSWORD (32 chars)
openssl rand -base64 32

# Untuk JWT_SECRET (64 chars)
openssl rand -base64 64
```

### 3. Build & start

```bash
# Build image
docker compose build

# Start postgres + app
docker compose up -d

# Run migrations (sekali aja, di first deploy)
docker compose --profile migrate up migrate
```

Cek status:

```bash
docker compose ps
docker compose logs -f app
```

### 4. Verify

```bash
curl http://localhost:8080/health
```

Response yang diharapkan:

```json
{
  "success": true,
  "data": {
    "status": "ok",
    "version": "0.5.0",
    "services": { "database": "ok" }
  }
}
```

### 5. Buat admin user pertama

```bash
docker compose exec postgres psql -U rootbox -d rootbox

-- Di psql:
-- 1. Register dulu via API
-- 2. Lalu promote ke admin:
UPDATE users
SET status='active', role='admin'
WHERE email='admin@yourdomain.com';
\q
```

---

## Reverse Proxy Setup (HTTPS)

### Opsi 1: Caddy (paling mudah, auto HTTPS)

`/etc/caddy/Caddyfile`:

```caddy
rootbox.yourdomain.com {
    reverse_proxy localhost:8080

    encode gzip

    header {
        Strict-Transport-Security "max-age=31536000; includeSubDomains"
    }

    # Untuk file upload besar
    request_body {
        max_size 2GB
    }
}
```

```bash
sudo systemctl restart caddy
```

### Opsi 2: Nginx + Certbot

`/etc/nginx/sites-available/rootbox`:

```nginx
server {
    listen 80;
    server_name rootbox.yourdomain.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name rootbox.yourdomain.com;

    # SSL cert (dari certbot)
    ssl_certificate /etc/letsencrypt/live/rootbox.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/rootbox.yourdomain.com/privkey.pem;

    # Ukuran upload max
    client_max_body_size 2G;

    # Timeout untuk upload besar
    proxy_read_timeout 300s;
    proxy_send_timeout 300s;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

```bash
sudo certbot --nginx -d rootbox.yourdomain.com
sudo systemctl reload nginx
```

---

## Production Checklist

Sebelum go-live:

- [ ] **Generate JWT_SECRET random** (jangan pakai default)
- [ ] **Generate DB_PASSWORD random**
- [ ] **HTTPS aktif** via reverse proxy
- [ ] **SendGrid API key** valid (test register user)
- [ ] **Admin user** sudah dibuat
- [ ] **Backup script** terjadwal (lihat BACKUP_RESTORE.md)
- [ ] **Firewall** hanya buka port 80, 443 (block 8080 langsung)
- [ ] **Storage volume** punya cukup space (disk monitoring)
- [ ] **Log retention** policy (logrotate atau Docker log driver)
- [ ] **Resource limits** di docker-compose (CPU, memory)
- [ ] **Default settings** review (quota, max file size, registration_open)
- [ ] **Email verification required** = true (production)
- [ ] **Maintenance mode** off

---

## Update / Upgrade

```bash
cd rootbox-backend
git pull origin main

# Rebuild image
docker compose build app

# Restart app (postgres tetap running)
docker compose up -d --no-deps app

# Run migration baru (jika ada)
docker compose --profile migrate up migrate

# Cek status
docker compose logs -f app
```

---

## Resource Recommendations

| Skala User | CPU | RAM | Storage |
|-----------|-----|-----|---------|
| < 50 user | 1 core | 1 GB | 10+ GB |
| 50-500 user | 2 cores | 2 GB | 100+ GB |
| 500-5000 user | 4 cores | 4 GB | 1+ TB |

> Storage = jumlah user × default quota. 100 user × 5 GB = 500 GB.

---

## Monitoring

Endpoint built-in:

- `GET /health` — overall status (DB connection)
- `GET /ping` — basic alive check

Untuk monitoring lanjut, integrasikan dengan:

- **Uptime Kuma** — ping `/health` setiap menit
- **Grafana + Loki** — agregasi log dari Docker
- **Prometheus** — (future, perlu metrics endpoint)

---

## Troubleshooting

### App tidak start

```bash
docker compose logs app
```

Cek:
- Database connection (postgres healthy?)
- JWT_SECRET di-set?
- Port 8080 sudah dipakai service lain?

### Database connection failed

```bash
docker compose exec postgres pg_isready -U rootbox
```

Pastikan `DB_HOST=postgres` (nama service di docker-compose), bukan `localhost`.

### File upload gagal (413)

- Cek `MAX_FILE_SIZE` di `.env`
- Cek `client_max_body_size` di Nginx
- Cek user storage quota tidak penuh

### Email tidak terkirim

- `SENDGRID_API_KEY` valid?
- Sender email sudah verified di SendGrid dashboard?
- Cek log: `docker compose logs app | grep email`

---

## Security Hardening

Lihat [SECURITY.md](./SECURITY.md) untuk detail lengkap.

Singkat:
- HTTPS wajib (bukan HTTP)
- Rate limiting otomatis aktif
- Security headers di-set otomatis
- Bcrypt cost 12 (default)
- JWT 15 menit access + 7 hari refresh
- Brute force lockout 5 attempts

---

## Backup & Restore

Lihat [BACKUP_RESTORE.md](./BACKUP_RESTORE.md) untuk panduan lengkap.

Quick backup:

```bash
# Database
docker compose exec postgres pg_dump -U rootbox rootbox > backup-$(date +%Y%m%d).sql

# Storage
tar czf storage-$(date +%Y%m%d).tar.gz storage/
```
