#!/usr/bin/env bash
# =============================================================================
# RootBox - Deployment Script
# =============================================================================
# Usage:
#   chmod +x deploy.sh
#   ./deploy.sh          # Full deploy (build + start + migrate)
#   ./deploy.sh update   # Update only (rebuild + restart, no migrate)
#   ./deploy.sh status   # Check status
#   ./deploy.sh logs     # Tail logs
#   ./deploy.sh stop     # Stop all services
# =============================================================================

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

log()  { echo -e "${GREEN}[RootBox]${NC} $1"; }
warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
err()  { echo -e "${RED}[ERROR]${NC} $1"; }

# Check prerequisites
check_deps() {
    if ! command -v docker &>/dev/null; then
        err "Docker tidak ditemukan. Install dulu: https://docs.docker.com/engine/install/ubuntu/"
        exit 1
    fi
    if ! docker compose version &>/dev/null; then
        err "Docker Compose v2 tidak ditemukan."
        exit 1
    fi
    log "Docker $(docker --version | awk '{print $3}') detected"
}

# Check .env exists
check_env() {
    if [ ! -f .env ]; then
        warn ".env belum ada. Membuat dari .env.example..."
        cp .env.example .env

        # Generate random secrets
        DB_PASS=$(openssl rand -base64 32 | tr -d '/+=' | head -c 32)
        JWT_SEC=$(openssl rand -base64 64 | tr -d '/+=' | head -c 64)

        sed -i "s/GANTI_DENGAN_PASSWORD_RANDOM/$DB_PASS/" .env
        sed -i "s/GANTI_DENGAN_SECRET_RANDOM_64_CHARS/$JWT_SEC/" .env

        warn "Secret sudah di-generate otomatis."
        warn "Edit .env untuk set domain dan SendGrid API key:"
        warn "  nano .env"
        echo ""
        exit 0
    fi

    # Validate critical env vars
    source .env
    if [[ "${JWT_SECRET:-}" == *"GANTI"* ]] || [[ -z "${JWT_SECRET:-}" ]]; then
        err "JWT_SECRET belum di-set di .env!"
        exit 1
    fi
    if [[ "${DB_PASSWORD:-}" == *"GANTI"* ]] || [[ "${DB_PASSWORD:-}" == "changeme" ]]; then
        err "DB_PASSWORD masih default! Ganti di .env"
        exit 1
    fi
}

# Full deploy
deploy() {
    log "Starting full deployment..."

    log "Building images..."
    docker compose build

    log "Starting services..."
    docker compose up -d

    log "Waiting for PostgreSQL to be healthy..."
    sleep 5

    log "Running database migrations..."
    docker compose --profile migrate up migrate

    echo ""
    log "Deployment selesai!"
    status
}

# Update (rebuild + restart)
update() {
    log "Updating RootBox..."

    log "Rebuilding images..."
    docker compose build

    log "Restarting services..."
    docker compose up -d

    echo ""
    log "Update selesai!"
    status
}

# Status check
status() {
    echo ""
    log "Service Status:"
    docker compose ps
    echo ""

    # Health check
    if curl -sf http://localhost:${LISTEN_PORT:-80}/health > /dev/null 2>&1; then
        log "Health check: ${GREEN}OK${NC}"
    else
        warn "Health check: backend belum ready (mungkin masih starting)"
    fi
}

# Tail logs
logs() {
    docker compose logs -f --tail=100
}

# Stop
stop() {
    log "Stopping all services..."
    docker compose down
    log "Stopped."
}

# ---------------------------------------------------------------------------
# Main
# ---------------------------------------------------------------------------
check_deps

case "${1:-deploy}" in
    deploy)
        check_env
        deploy
        ;;
    update)
        check_env
        update
        ;;
    status)
        status
        ;;
    logs)
        logs
        ;;
    stop)
        stop
        ;;
    *)
        echo "Usage: $0 {deploy|update|status|logs|stop}"
        exit 1
        ;;
esac