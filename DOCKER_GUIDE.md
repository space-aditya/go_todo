# Docker Setup Guide

This project includes Docker and Docker Compose configurations for both development and production environments.

## Files Overview

- **Dockerfile** - Multi-stage production build. Builds the frontend, then builds the Go backend with the embedded frontend.
- **Dockerfile.dev** - Development build. Just the Go backend for use with docker-compose.dev.yml.
- **docker-compose.yml** - Production setup with the full application and PostgreSQL.
- **docker-compose.dev.yml** - Development setup with separate frontend (hot-reload), backend, and PostgreSQL containers.
- **.env.example** - Example environment variables file.

## Quick Start: Production with Docker Compose

The easiest way to run the full application:

```bash
# Copy the environment file
cp .env.example .env

# Start all services
docker compose up --build -d

# View logs
docker compose logs -f

# Stop services
docker compose down
```

The application will be available at `http://localhost:3000`

## Development with Docker Compose

For development with hot-reload of the frontend and backend:

```bash
# Start development environment
docker compose -f docker-compose.dev.yml up --build

# In another terminal, view logs
docker compose -f docker-compose.dev.yml logs -f
```

Then:
- Frontend (with Vite dev server): `http://localhost:5173`
- Backend API: `http://localhost:8080`
- PostgreSQL: `localhost:5432`

The frontend will hot-reload when you make changes. The backend will restart when you modify Go files.

## Environment Variables

You can customize the setup with environment variables. Create a `.env` file based on `.env.example`:

```env
# Database Configuration
POSTGRES_USER=todoapp
POSTGRES_PASSWORD=todopass
POSTGRES_DB=todos
POSTGRES_PORT=5432

# Application Configuration
APP_PORT=3000
APP_ENV=production
BACKEND_PORT=8080        # for docker-compose.dev.yml
FRONTEND_PORT=5173       # for docker-compose.dev.yml
```

## Production Deployment

### Build the Docker Image

```bash
docker build -t my-todo-app:latest .
```

### Run with Docker Compose

```bash
docker compose up -d
```

### Manual Docker Run

If you prefer to run containers individually:

```bash
# Start PostgreSQL
docker run -d \
  --name todo-postgres \
  -e POSTGRES_USER=todoapp \
  -e POSTGRES_PASSWORD=todopass \
  -e POSTGRES_DB=todos \
  -p 5432:5432 \
  -v postgres_data:/var/lib/postgresql/data \
  postgres:17-alpine

# Wait for PostgreSQL to be ready, then start the app
docker run -d \
  --name todo-app \
  --link todo-postgres \
  -e DATABASE_URL="postgres://todoapp:todopass@todo-postgres:5432/todos?sslmode=disable" \
  -e LISTEN_ADDR=:3000 \
  -e APP_ENV=production \
  -p 3000:3000 \
  my-todo-app:latest
```

## Common Tasks

### View Logs

```bash
# All services
docker compose logs -f

# Specific service
docker compose logs -f app
docker compose logs -f postgres
```

### Stop Services

```bash
docker compose down
```

### Remove Everything (including data)

```bash
docker compose down -v
```

### Rebuild Images

```bash
docker compose build --no-cache
```

### Access PostgreSQL Console

```bash
docker exec -it todo-postgres psql -U todoapp -d todos
```

### Check Container Status

```bash
docker compose ps
```

## Troubleshooting

### Application fails to connect to database

Make sure:
1. PostgreSQL is healthy: `docker compose ps` should show postgres as "healthy"
2. Wait 10-15 seconds for PostgreSQL to initialize
3. Check the DATABASE_URL environment variable matches the PostgreSQL credentials

### Frontend not updating on code changes (dev)

- The volume mount should be working. Check `docker compose logs frontend` for errors.
- Try rebuilding: `docker compose -f docker-compose.dev.yml build --no-cache`

### Port Already in Use

Change the port in the `.env` file or docker-compose file:
- APP_PORT for the main application
- POSTGRES_PORT for the database
- FRONTEND_PORT for the dev frontend

### Build Takes Too Long

The first build downloads all dependencies. Subsequent builds will be faster due to Docker layer caching. Use `docker compose build --no-cache` to force a fresh build.

## Performance Tips

1. **Development**: Use `docker-compose.dev.yml` for hot-reload and faster feedback loops
2. **Production**: Use the multi-stage `Dockerfile` for optimized image size
3. **Volume Mounts**: Development mounts the entire project for hot-reload; production uses pre-built artifacts
4. **Database**: PostgreSQL data persists in named volumes, so you don't lose data on container restart

## Health Checks

Both docker-compose files include health checks:
- PostgreSQL checks if it's ready to accept connections
- The application waits for PostgreSQL to be healthy before starting

## Security Notes

⚠️ **Development Only**: The `.env.example` contains default credentials suitable only for development.

For production:
- Use strong passwords for POSTGRES_PASSWORD
- Set APP_ENV to "production" for optimized logging
- Consider using Docker secrets or environment variable management systems
- Use proper network policies and firewalls
