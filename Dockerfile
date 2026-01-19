# Build stage for Go binaries
FROM golang:1.22-alpine AS go-builder

# Install build dependencies (including gcc for CGO/SQLite)
RUN apk add --no-cache git ca-certificates tzdata gcc musl-dev

WORKDIR /app

# Copy go mod file
COPY go.mod ./

# Copy source code first for go mod tidy
COPY . .

# Download dependencies and generate go.sum
RUN go mod tidy

# Build binaries with CGO enabled for SQLite
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-w -s" -o /bin/dockup-daemon ./cmd/daemon
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-w -s" -o /bin/dockup-api ./cmd/api

# Build stage for React frontend
FROM node:20-alpine AS web-builder

WORKDIR /app

# Copy package files
COPY web/package*.json ./

# Install dependencies
RUN npm install --legacy-peer-deps

# Copy web source code
COPY web/ .

# Build the frontend
RUN npm run build

# Final production image
FROM alpine:3.19

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata curl

# Install Docker CLI from edge repository (newer version)
RUN apk add --no-cache --repository=https://dl-cdn.alpinelinux.org/alpine/edge/community docker-cli docker-cli-compose

# Copy Go binaries
COPY --from=go-builder /bin/dockup-daemon /usr/local/bin/dockup-daemon
COPY --from=go-builder /bin/dockup-api /usr/local/bin/dockup-api

# Copy frontend static files
COPY --from=web-builder /app/dist /var/www/dashboard

# Copy entrypoint script
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh

# Create data directories
RUN mkdir -p /data /etc/dockup /var/www/dashboard

# Environment variables for component control
ENV DOCKUP_ENABLE_DAEMON=true
ENV DOCKUP_ENABLE_API=true
ENV DOCKUP_ENABLE_DASHBOARD=true
ENV DOCKUP_API_PORT=8080
ENV DOCKUP_CONFIG_PATH=/etc/dockup/config.yaml

EXPOSE 8080

VOLUME ["/data", "/etc/dockup"]

ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
