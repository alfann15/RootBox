# Backup & Restore Guide

> Strategy backup untuk RootBox: database PostgreSQL + filesystem storage.

---

## Apa yang Harus di-Backup

| Item | Lokasi | Frekuensi |
|------|--------|-----------|
| Database PostgreSQL | Volume `postgres_data` | Daily |
| File storage user | Volume `rootbox_storage` | Daily / on-change |
| `.env` config | Repo / vault | On-change |
| TLS certificate | Reverse proxy | Auto (Caddy/Certbot) |

**TIDAK perlu di-backup:**
- Binary app (rebuild dari source)
- Docker image (rebuild)
- Migration files (di repo)

---

## Manual Backup

### 1. Database

```bash
# Compressed dump
docker compose exec postgres pg_dump -U rootbox -F c rootbox \
    > backup-db-$(date +%Y%m%d-%H%M).dump

# Atau plain SQL (lebih mudah inspect)
docker compose exec postgres pg_dump -U rootbox rootbox \
    > backup-db-$(date +%Y%m%d-%H%M).sql
```

### 2. Filesystem storage

```bash
# Tar + gzip
docker run --rm \
    -v rootbox-backend_rootbox_storage:/data:ro \
    -v $(pwd):/backup \
    alpine tar czf /backup/backup-storage-$(date +%Y%m%d-%H%M).tar.gz -C /data .
```

### 3. Konfigurasi (`.env`)

```bash
cp .env backup-env-$(date +%Y%m%d).env
# Encrypt jika perlu:
gpg -c backup-env-$(date +%Y%m%d).env
```

---

## Automated Backup Script

`/usr/local/bin/rootbox-backup.sh`:

```bash
#!/bin/bash
set -e

BACKUP_DIR="/var/backups/rootbox"
DATE=$(date +%Y%m%d-%H%M)
RETENTION_DAYS=30

mkdir -p "$BACKUP_DIR"

cd /opt/rootbox-backend  # adjust to your install path

# 1. Database
echo "[$(date)] Backup database..."
docker compose exec -T postgres pg_dump -U rootbox -F c rootbox \
    | gzip > "$BACKUP_DIR/db-$DATE.dump.gz"

# 2. Storage
echo "[$(date)] Backup storage..."
docker run --rm \
    -v rootbox-backend_rootbox_storage:/data:ro \
    -v "$BACKUP_DIR":/backup \
    alpine tar czf "/backup/storage-$DATE.tar.gz" -C /data .

# 3. Cleanup old backups
echo "[$(date)] Cleanup backups older than $RETENTION_DAYS days..."
find "$BACKUP_DIR" -type f -mtime +$RETENTION_DAYS -delete

echo "[$(date)] Backup completed: $BACKUP_DIR"
```

Set permissions & schedule:

```bash
sudo chmod +x /usr/local/bin/rootbox-backup.sh

# Cron: daily 2 AM
sudo crontab -e
# Tambahkan:
0 2 * * * /usr/local/bin/rootbox-backup.sh >> /var/log/rootbox-backup.log 2>&1
```

---

## Backup ke Remote Storage

### S3 / S3-compatible (MinIO, Wasabi, Backblaze)

Tambahkan di akhir script:

```bash
# Install awscli dulu: apt install awscli
aws s3 sync "$BACKUP_DIR" s3://your-bucket/rootbox-backups/ \
    --exclude "*.log" \
    --storage-class STANDARD_IA
```

### rsync ke remote server

```bash
rsync -avz --delete "$BACKUP_DIR/" \
    user@backup-server:/backups/rootbox/
```

---

## Restore

### 1. Restore Database

**Stop app dulu** (biar tidak ada write):

```bash
docker compose stop app
```

**Restore dari `pg_dump -F c` (compressed):**

```bash
# Drop & recreate database
docker compose exec postgres psql -U rootbox -c "DROP DATABASE IF EXISTS rootbox;"
docker compose exec postgres psql -U rootbox -c "CREATE DATABASE rootbox;"

# Restore
gunzip -c backup-db-20260517.dump.gz | \
    docker compose exec -T postgres pg_restore -U rootbox -d rootbox -v
```

**Restore dari plain SQL:**

```bash
cat backup-db-20260517.sql | \
    docker compose exec -T postgres psql -U rootbox -d rootbox
```

### 2. Restore Storage

```bash
# Stop app
docker compose stop app

# Clear current storage volume
docker run --rm \
    -v rootbox-backend_rootbox_storage:/data \
    alpine sh -c "rm -rf /data/*"

# Restore from backup
docker run --rm \
    -v rootbox-backend_rootbox_storage:/data \
    -v $(pwd):/backup \
    alpine tar xzf /backup/backup-storage-20260517.tar.gz -C /data

# Fix ownership
docker run --rm \
    -v rootbox-backend_rootbox_storage:/data \
    alpine chown -R 1000:1000 /data

# Restart app
docker compose start app
```

### 3. Verify

```bash
docker compose logs -f app

# Test login dan list files
curl -X POST http://localhost:8080/api/v1/auth/login \
    -H "Content-Type: application/json" \
    -d '{"identifier":"admin","password":"yourpassword"}'
```

---

## Disaster Recovery

Skenario worst-case: server lama hilang, restore di server baru.

### 1. Provision server baru

Install Docker + clone repo:

```bash
git clone https://github.com/yourname/rootbox-backend.git
cd rootbox-backend
```

### 2. Copy backup files

Dari S3 / external:

```bash
aws s3 sync s3://your-bucket/rootbox-backups/ ./backups/
```

### 3. Restore `.env`

```bash
gpg -d backup-env-20260517.env.gpg > .env
```

### 4. Start stack & restore

```bash
docker compose up -d postgres
sleep 10  # tunggu DB ready

# Restore DB
gunzip -c backups/db-20260517.dump.gz | \
    docker compose exec -T postgres pg_restore -U rootbox -d rootbox -C

# Start app
docker compose up -d app

# Restore storage
docker run --rm \
    -v rootbox-backend_rootbox_storage:/data \
    -v $(pwd)/backups:/backup \
    alpine tar xzf /backup/storage-20260517.tar.gz -C /data
```

### 5. Verify integrity

```bash
# Check file checksum
docker compose exec postgres psql -U rootbox -d rootbox -c \
    "SELECT id, filename, checksum FROM files LIMIT 10;"
```

Anda bisa run script untuk verify SHA-256 file di filesystem masih match dengan `checksum` di DB.

---

## Backup Verification

**Penting**: backup yang tidak pernah ditest = tidak ada backup.

Setiap bulan, lakukan test restore di staging environment:

```bash
# Spin up staging
docker compose -f docker-compose.staging.yml up -d

# Restore backup terakhir
./test-restore.sh latest

# Login dan verify random user
# Verify random file integrity
```

---

## Best Practices

- ✅ **3-2-1 rule**: 3 copy, 2 media berbeda, 1 off-site
- ✅ **Encrypt** backup yang berisi data sensitif
- ✅ **Test restore** monthly
- ✅ **Monitor** backup script (alert jika gagal)
- ✅ **Versioning** di S3 (object versioning)
- ✅ **Retention policy** sesuai kebutuhan compliance
- ❌ **JANGAN** simpan backup di server yang sama
- ❌ **JANGAN** percaya 1 source of backup saja
