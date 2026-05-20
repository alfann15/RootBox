# RootBox - Tech Stack

> Keputusan teknologi final untuk RootBox v1.0

---

## Backend

| Component | Technology | Reason |
|-----------|-----------|--------|
| Language | **Go 1.22+** | Performant, simple, single binary |
| Framework | **Fiber v2** | Express-like, fast, good DX |
| Database | **PostgreSQL 15+** | Reliable, mature, JSON support |
| ORM/Query | **GORM** atau **sqlc** | Type-safe queries |
| Migration | **golang-migrate** | Standard Go migration tool |
| Auth | **JWT (golang-jwt/jwt)** | Stateless, scalable |
| Password Hash | **bcrypt** (`golang.org/x/crypto/bcrypt`) | Industry standard |
| Validation | **go-playground/validator** | Struct validation |
| Config | **viper** atau **godotenv** | Environment management |
| Logger | **zap** atau **zerolog** | Structured logging |
| Email | **SendGrid Go SDK** | Email delivery |
| File Upload | Fiber multipart + custom handler | Built-in |
| Storage | **Local filesystem** (`/var/rootbox/storage`) | Self-hosted |
| Cache | **Redis** (optional, untuk session/rate limit) | Fast in-memory |
| Background Job | **asynq** (Redis-based) | Thumbnail, cleanup, dll |

## Development Tools

| Tool | Purpose |
|------|---------|
| **air** | Hot reload saat development |
| **swaggo/swag** | Auto-generate Swagger docs dari komentar |
| **golangci-lint** | Linter |
| **testify** | Testing assertions |
| **mockery** | Generate mocks untuk testing |
| **Postman / Bruno** | API testing |

## Deployment

| Item | Choice |
|------|--------|
| Container | Docker + docker-compose |
| Reverse Proxy | Nginx / Caddy (untuk HTTPS, static files) |
| Process Manager | systemd atau Docker |
| OS | Linux (Ubuntu 22.04 LTS rekomendasi) |

## Project Structure (Go Fiber)

```
rootbox-backend/
├── cmd/
│   └── server/
│       └── main.go                 # Entry point
├── internal/
│   ├── config/                     # Config loader
│   ├── database/                   # DB connection, migrations
│   ├── models/                     # Database models
│   ├── repositories/               # Data access layer
│   ├── services/                   # Business logic
│   ├── handlers/                   # HTTP handlers (controllers)
│   ├── middleware/                 # Auth, logging, rate limit
│   ├── routes/                     # Route definitions
│   ├── utils/                      # Helpers (jwt, hash, dll)
│   └── validators/                 # Custom validators
├── pkg/
│   ├── mailer/                     # SendGrid wrapper
│   └── storage/                    # Filesystem storage abstraction
├── migrations/                     # SQL migration files
├── storage/                        # File storage root (gitignored)
│   └── users/
│       └── {user_id}/
├── docs/                           # Documentation
│   ├── PLANNING.md
│   ├── TECH_STACK.md
│   ├── API_SPEC.md
│   └── DATABASE_SCHEMA.md
├── tests/                          # Integration tests
├── .env.example
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Environment Variables

```env
# Server
APP_ENV=development
APP_PORT=8080
APP_URL=http://localhost:8080
FRONTEND_URL=http://localhost:3000

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=rootbox
DB_PASSWORD=secret
DB_NAME=rootbox
DB_SSLMODE=disable

# JWT
JWT_SECRET=your-super-secret-key-min-32-chars
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=7d

# Storage
STORAGE_PATH=./storage
MAX_FILE_SIZE=2147483648         # 2 GB in bytes
DEFAULT_USER_QUOTA=5368709120    # 5 GB in bytes

# SendGrid
SENDGRID_API_KEY=SG.xxxxx
MAIL_FROM_EMAIL=noreply@rootbox.com
MAIL_FROM_NAME=RootBox

# Redis (optional)
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# Rate Limit
RATE_LIMIT_GENERAL=100   # requests per minute
RATE_LIMIT_AUTH=5        # requests per minute

# Trash
TRASH_RETENTION_DAYS=30
```

## Required Go Packages

```bash
go get github.com/gofiber/fiber/v2
go get github.com/gofiber/fiber/v2/middleware/cors
go get github.com/gofiber/fiber/v2/middleware/logger
go get github.com/gofiber/fiber/v2/middleware/limiter
go get github.com/gofiber/fiber/v2/middleware/recover
go get github.com/gofiber/jwt/v3
go get github.com/golang-jwt/jwt/v5
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get github.com/joho/godotenv
go get github.com/go-playground/validator/v10
go get golang.org/x/crypto/bcrypt
go get github.com/sendgrid/sendgrid-go
go get github.com/google/uuid
go get go.uber.org/zap
go get -tool github.com/swaggo/swag/cmd/swag
```
