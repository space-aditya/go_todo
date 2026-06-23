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
LISTEN_ADDR="${LISTEN_ADDR:-:8080}"    # Backend API port
APP_ENV="${APP_ENV:-development}"     # "production" for JSON logs

# Frontend settings
FRONTEND_DIR="internal/frontend"      # path to React app
START_FRONTEND="${START_FRONTEND:-yes}"  # set to "no" to disable

# Database URL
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

# 2. Wait until PostgreSQL is ready
echo -n "⏳ Waiting for PostgreSQL to be ready"
until docker exec "${PG_CONTAINER_NAME}" pg_isready -U "${PG_USER}" -d "${PG_DATABASE}" &>/dev/null; do
    sleep 1
    echo -n "."
done
echo " ready!"

# 3. Run the backend
echo "🌐 Starting backend API server on ${LISTEN_ADDR} (${APP_ENV} mode)..."
export LISTEN_ADDR
export APP_ENV
go run ./cmd/server &
BACKEND_PID=$!

# 4. Start frontend dev server (if enabled and the directory exists)
if [ "${START_FRONTEND}" = "yes" ] && [ -d "${FRONTEND_DIR}" ]; then
    echo "🎨 Starting React frontend from ${FRONTEND_DIR}..."
    cd "${FRONTEND_DIR}"

    # Install dependencies if node_modules missing
    if [ ! -d "node_modules" ]; then
        echo "  ↪ Installing npm dependencies..."
        npm install
    fi

    # Export the backend URL so Vite can proxy or the app can use it directly
    export VITE_API_BASE_URL="http://localhost${LISTEN_ADDR}"
    npm run dev &
    FRONTEND_PID=$!
    cd - >/dev/null
else
    echo "ℹ️  Frontend not started (START_FRONTEND=${START_FRONTEND} or ${FRONTEND_DIR} missing)"
fi

# Cleanup on exit
cleanup() {
    echo "🛑 Shutting down..."
    kill ${BACKEND_PID} 2>/dev/null || true
    if [ -n "${FRONTEND_PID:-}" ]; then
        kill ${FRONTEND_PID} 2>/dev/null || true
    fi
    exit 0
}
trap cleanup SIGINT SIGTERM

echo "✅ All services started. Press Ctrl+C to stop."
wait