# Stage 1: Build the frontend
FROM node:26-alpine AS frontend-builder

WORKDIR /app/internal/frontend

# Copy frontend dependencies
COPY internal/frontend/package.json ./
COPY internal/frontend/package-lock.json* ./

# Install dependencies
RUN npm ci

# Copy frontend source
COPY internal/frontend/src ./src
COPY internal/frontend/public ./public
COPY internal/frontend/index.html ./
COPY internal/frontend/tsconfig*.json ./
COPY internal/frontend/vite.config.ts ./

# Build frontend
RUN npm run build

# Verify dist folder was created
RUN test -d ./dist || (echo "Error: frontend dist build failed" && exit 1)


# Stage 2: Build the Go backend
FROM golang:1.26-alpine AS backend-builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod ./
COPY go.sum* ./

# Download dependencies
RUN go mod download

# Copy the entire source
COPY . .

# Copy built frontend from stage 1 (must be before go build for embed)
COPY --from=frontend-builder /app/internal/frontend/dist ./internal/frontend/dist

# Verify dist folder exists
RUN test -d ./internal/frontend/dist || (echo "Error: frontend/dist not found" && exit 1)

# Build the backend with embedded frontend
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server


# Stage 3: Runtime container
FROM alpine:3.20

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache ca-certificates postgresql-client

# Copy the built binary from builder
COPY --from=backend-builder /app/server .
COPY --from=backend-builder /app/migrations ./migrations

# Expose port
EXPOSE 3000

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD /app/server --health || exit 1

# Run the application
CMD ["./server"]
