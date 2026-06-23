# Monaire Assessment Todo App

A simple todo application built with a Go backend, React/Vite frontend, and PostgreSQL persistence.

## Tech stack

- Go 1.26
- React 19 + Vite
- PostgreSQL 17
- Docker / Docker Compose
- `chi` router, `zap` logging, `migrate` for DB migrations

## Project structure

- `cmd/server` - backend server entrypoint
- `internal/frontend` - React frontend app
- `internal/store` - backend data store implementations
- `internal/handler` - HTTP request handlers
- `internal/middleware` - HTTP middleware
- `migrations` - database migration SQL files
- `Dockerfile` - multi-stage production build
- `docker-compose.yml` - production setup with backend and PostgreSQL

## Prerequisites

- Docker
- Docker Compose

## Run with Docker

```bash
docker compose build --no-cache
docker compose up -d
```

The application will be available at `http://localhost:3000`

## Database migrations

Migrations are stored in `migrations/`. Run any migration tool that works with this directory structure, for example `golang-migrate`.

## Notes

- The production Docker image builds the frontend and copies the built assets into the Go server image.
- The backend reads `DATABASE_URL`, `LISTEN_ADDR`, and `APP_ENV` from the environment.
