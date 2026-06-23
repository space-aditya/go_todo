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
- `Dockerfile` - production multi-stage container build
- `Dockerfile.dev` - development backend container
- `docker-compose.dev.yml` - local dev environment with frontend, backend, and Postgres
- `docker-compose.yml` - production-ready compose setup for backend and Postgres

## Prerequisites

- Docker
- Docker Compose
- Go 1.26+ (for local development without Docker)
- Node.js 26+ and npm (for frontend local development without Docker)

## Run in development with Docker Compose

This is the recommended developer flow.

```bash
docker compose -f docker-compose.dev.yml up --build
```

Then:
- backend API will be available at `http://localhost:8080`
- frontend dev server will be available at `http://localhost:5173`

## Run production container locally

Build the production image and start the service with PostgreSQL:

```bash
docker compose up --build -d
```

Stop everything:

```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml down
```

## Run locally without Docker

### Option A: Local Postgres and local API

Run a local PostgreSQL instance on `localhost:5432` with:
- user: `todoapp`
- password: `todopass`
- database: `todos`

Then start the backend:

```bash
export DATABASE_URL="postgres://todoapp:todopass@localhost:5432/todos?sslmode=disable"
export LISTEN_ADDR=":8080"
export APP_ENV="development"
go run ./cmd/server
```

Start the frontend:

```bash
cd internal/frontend
npm install
npm run dev -- --host 0.0.0.0
```

Set `VITE_API_BASE_URL` if needed to point to the backend, for example:

```bash
export VITE_API_BASE_URL="http://localhost:8080"
```

### Option B: Postgres in Docker, backend locally

If you want to keep Postgres in Docker but run the API locally, start just the Postgres service from the Docker Compose file:

```bash
docker compose -f docker-compose.dev.yml up -d postgres
```

Then point the backend at the Docker Postgres instance:

```bash
export DATABASE_URL="postgres://todoapp:todopass@localhost:5432/todos?sslmode=disable"
export LISTEN_ADDR=":8080"
export APP_ENV="development"
go run ./cmd/server
```

If the database container is not ready yet, wait for the container to finish its startup health check:

```bash
docker compose -f docker-compose.dev.yml ps
```

Then start the frontend locally as above:

```bash
cd internal/frontend
npm install
npm run dev -- --host 0.0.0.0
```

Set `VITE_API_BASE_URL` if needed:

```bash
export VITE_API_BASE_URL="http://localhost:8080"
```

## Useful commands

From the repository root:

- `make dev` - start the development environment with `docker-compose.dev.yml`
- `make prod` - build and run production containers in detached mode
- `make down` - stop both compose stacks
- `make logs` - tail development container logs
- `make build` - build the production Docker image
- `make clean` - stop compose stacks and remove volumes

## Database migrations

Migrations are stored in `migrations/`. Run any migration tool that works with this directory structure, for example `golang-migrate`.

## Notes

- The frontend is served separately in development by Vite.
- The production Docker image builds the frontend and copies the built assets into the Go server image.
- The backend reads `DATABASE_URL`, `LISTEN_ADDR`, and `APP_ENV` from the environment.
