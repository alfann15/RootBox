# RootBox Backend

> Self-hosted cloud storage backend, mirip Nextcloud.
> Built with **Go Fiber** + **PostgreSQL** + filesystem storage.

[![Status](https://img.shields.io/badge/status-v1.0--ready-green)]()
[![Go Version](https://img.shields.io/badge/go-1.22%2B-blue)]()
[![License](https://img.shields.io/badge/license-TBD-lightgrey)]()

---

## Features

✅ **Authentication** — register, login (email/username), email verification, JWT, refresh token, brute force protection
✅ **File & Folder Management** — upload (single + chunked), download, preview, thumbnail, rename, move, copy, soft delete
✅ **Sharing** — public/private link, password protection, expiry, permission level (view/download/edit)
✅ **Trash** — soft delete dengan retention 30 hari, restore, empty trash, auto cleanup
✅ **Search** — fuzzy match dengan word_similarity, filter by type/date/size/folder
✅ **Admin Panel** — user CRUD, suspend/activate, quota, role, analytics, activity log, system settings
✅ **Security** — rate limiting, security headers, CORS, audit trail
✅ **Production Ready** — Docker, Swagger docs, structured logging, graceful shutdown, cron jobs

---

## Documentation

Folder [`docs/`](./docs):

- **Planning & Design**
  - [PLANNING.md](./docs/PLANNING.md) — Fitur fix & workflow
  - [TECH_STACK.md](./docs/TECH_STACK.md) — Tech decisions & project structure
  - [API_SPEC.md](./docs/API_SPEC.md) — REST API documentation
  - [DATABASE_SCHEMA.md](./docs/DATABASE_SCHEMA.md) — ERD & schema
  - [ROADMAP.md](./docs/ROADMAP.md) — Development roadmap (7 phase)
- **Operations**
  - [DEPLOYMENT.md](./docs/DEPLOYMENT.md) — Production deployment guide
  - [BACKUP_RESTORE.md](./docs/BACKUP_RESTORE.md) — Backup strategy
  - [SECURITY.md](./docs/SECURITY.md) — Security features & hardening

---

## Quick Start (Development)

### Prerequisites

- **Go** 1.22+
- **PostgreSQL** 13+
- **Git**

### Install dev tools

```powershell
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
go install github.com/air-verse/air@latest
go install github.com/go-task/task/v3/cmd/task@latest
go install github.com/swaggo/swag/cmd/swag@latest
```

### Setup

```powershell
# Clone & install deps
git clone https://github.com/yourname/rootbox-backend.git
cd rootbox-backend
go mod download

# Setup database
psql -U postgres -c "CREATE DATABASE rootbox;"

# Setup .env
Copy-Item .env.example .env
# Edit .env: DB_PASSWORD, JWT_SECRET, SENDGRID_API_KEY (optional)

# Run migrations
task migrate-up

# Start server
task dev          # hot reload
# atau
task run          # tanpa hot reload
```

Server akan jalan di `http://localhost:8080`.

### Verify

```powershell
curl http://localhost:8080/health
```

### API Documentation

Swagger UI: `http://localhost:8080/docs/index.html`

---

## Quick Start (Production via Docker)

```bash
# Setup .env (lihat docs/DEPLOYMENT.md)
cp .env.example .env
nano .env

# Build & start
docker compose up -d

# Run migrations
docker compose --profile migrate up migrate

# Verify
curl http://localhost:8080/health
```

📖 **Lengkap di [docs/DEPLOYMENT.md](./docs/DEPLOYMENT.md)**

---

## Available Tasks

```powershell
task --list           # Show all tasks
task run              # Run development server
task dev              # Run with hot reload
task build            # Build binary
task build-prod       # Build production binary (optimized)
task test             # Run tests
task test-cover       # Run tests with coverage
task lint             # Run linter
task fmt              # Format code

task migrate-up       # Apply migrations
task migrate-down     # Rollback last migration
task migrate-status   # Show current version
task migrate-create -- name_of_migration

task swag             # Generate Swagger docs
task docker-build     # Build Docker image
task docker-up        # Start full stack
task docker-down      # Stop stack
task docker-migrate   # Run migrations via docker

task install-tools    # Install all dev tools
```

---

## Project Structure

```
rootbox-backend/
├── cmd/
│   └── server/         # Entry point (main.go)
├── internal/
│   ├── config/         # Config loader
│   ├── database/       # DB connection
│   ├── models/         # Database models
│   ├── repositories/   # Data access layer
│   ├── services/       # Business logic
│   ├── handlers/       # HTTP handlers
│   ├── middleware/     # Auth, rate limit, security headers
│   ├── routes/         # Route definitions
│   ├── utils/          # JWT, password, file validation, etc.
│   └── validators/     # Custom validators
├── pkg/
│   ├── mailer/         # SendGrid wrapper + templates
│   └── storage/        # Filesystem storage abstraction
├── migrations/         # SQL migration files (11)
├── storage/users/      # User file storage (gitignored)
├── docs/
│   ├── *.md            # Documentation
│   └── swagger/        # Generated Swagger docs
├── tests/              # PowerShell test scripts
├── Dockerfile
├── docker-compose.yml
├── Taskfile.yml
└── go.mod
```

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.22+ |
| Framework | Fiber v2 |
| Database | PostgreSQL 13+ |
| ORM | pgx/v5 (raw SQL) |
| Migration | golang-migrate |
| Auth | JWT (golang-jwt/jwt) |
| Password | bcrypt |
| Validation | go-playground/validator |
| Logger | zap |
| Email | SendGrid (atau LogMailer fallback) |
| Storage | Local filesystem |
| Cron | robfig/cron |
| API Docs | Swagger / OpenAPI |
| Container | Docker + docker-compose |

---

## Current Phase

**Phase 5: Polish & Production Ready** ✅

Lihat [ROADMAP.md](./docs/ROADMAP.md) untuk progress lengkap.

```
Phase 0: Foundation Setup        ✅
Phase 1: Core Authentication     ✅
Phase 2: File & Folder           ✅
Phase 3: Sharing & Trash         ✅
Phase 4: Search & Admin Panel    ✅
Phase 5: Polish & Production     ✅  ← Current
Phase 6: Frontend (optional)     🔲
Phase 7: v2.0 Features           🔲
```

---

## License

TBD

## Contributing

TBD
