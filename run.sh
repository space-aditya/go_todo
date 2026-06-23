#!/usr/bin/env bash
set -euo pipefail

# ───────────────────────── Configuration ─────────────────────────
# PostgreSQL container settings
PG_CONTAINER_NAME="todo-postgres"
PG_VERSION="17"
PG_PORT=5432
PG_USER="todoapp"
PG_PASSWORD="todopass"
PG_DATABASE="todos"

# Server settings
LISTEN_ADDR="${LISTEN_ADDR:-:3000}"
APP_ENV="${APP_ENV:-development}"   # change to "production" for JSON logging

# Database URL that the Go application will use
export DATABASE_URL="postgres://${PG_USER}:${PG_PASSWORD}@localhost:${PG_PORT}/${PG_DATABASE}?sslmode=disable"

# ─────────────────────────────────────────────────────────────────
# 1. Start PostgreSQL container (idempotent)
if docker ps -a --format '{{.Names}}' | grep -q "^${PG_CONTAINER_NAME}$"; then
    if ! docker ps --format '{{.Names}}' | grep -q "^${PG_CONTAINER_NAME}$"; then
        echo "🔁 Starting existing PostgreSQL container..."
        docker start "${PG_CONTAINER_NAME}" >/dev/null
    else
        echo "✅ PostgreSQL container already running."
    fi
else
    echo "🚀 Creating and starting PostgreSQL container..."
    docker run -d \
        --name "${PG_CONTAINER_NAME}" \
        -p ${PG_PORT}:5432 \
        -e POSTGRES_USER="${PG_USER}" \
        -e POSTGRES_PASSWORD="${PG_PASSWORD}" \
        -e POSTGRES_DB="${PG_DATABASE}" \
        postgres:${PG_VERSION} >/dev/null
fi

# 2. Wait until PostgreSQL is ready to accept connections
echo -n "⏳ Waiting for PostgreSQL to be ready"
until docker exec "${PG_CONTAINER_NAME}" pg_isready -U "${PG_USER}" -d "${PG_DATABASE}" &>/dev/null; do
    sleep 1
    echo -n "."
done
echo " ready!"

# 3. Run the application
echo "🌐 Starting Todo API server on ${LISTEN_ADDR} (${APP_ENV} mode)..."
export LISTEN_ADDR
export APP_ENV
go run ./cmd/server