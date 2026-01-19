# Dockup - Docker Auto-Update System

A comprehensive Docker container auto-update system that automatically monitors and updates running containers when new images are available in registries. Inspired by Watchtower and What's Up Docker, with enhanced features including a web dashboard, rollback capabilities, update windows, and label-based configuration.

## Features

- **Automatic Updates**: Monitors container image registries and automatically updates containers when new versions are available
- **Label-Based Configuration**: Configure update policies per-container using Docker labels (Traefik-style)
- **Update Windows**: Schedule updates within specific time ranges to avoid disruption during business hours
- **Version Filtering**: Semantic versioning support - update only patch/minor versions, skip major updates
- **Rollback Mechanism**: Automatically rollback if health checks fail after update
- **Multi-Registry Support**: Docker Hub, private registries, and more
- **Web Dashboard**: Real-time container status, update history, and configuration UI
- **Notifications**: Webhook, Slack, Email, Discord notifications for update events
- **Multi-Host Support**: Manage containers across multiple Docker hosts

## Quick Start

### Using Docker Compose

```bash
# Clone the repository
git clone https://github.com/docker-automation/dockup.git
cd dockup

# Create configuration
mkdir -p config
cp config/config.example.yaml config/config.yaml

# Start the services
docker-compose up -d
```

### Using Docker Run

```bash
# Run the daemon
docker run -d \
  --name dockup-daemon \
  -v /var/run/docker.sock:/var/run/docker.sock:ro \
  -v $(pwd)/config:/etc/dockup:ro \
  dockup/daemon

# Run the API server
docker run -d \
  --name dockup-api \
  -p 8080:8080 \
  -v /var/run/docker.sock:/var/run/docker.sock:ro \
  -v $(pwd)/config:/etc/dockup:ro \
  dockup/api
```

## Configuration

### Label-Based Configuration (Recommended)

Configure containers using Docker labels. This is the recommended approach as it makes configuration container-centric and portable.

```yaml
# docker-compose.yml
services:
  webapp:
    image: myapp:1.2.3
    labels:
      # Enable automatic updates
      - "docker.auto-update.enable=true"
      - "docker.auto-update.mode=auto"
      - "docker.auto-update.version-constraint=~1.2"  # Only patch updates
      
      # Update windows - only during maintenance hours
      - "docker.auto-update.window.days=monday,tuesday,wednesday,thursday,friday"
      - "docker.auto-update.window.start=02:00"
      - "docker.auto-update.window.end=04:00"
      - "docker.auto-update.window.timezone=America/New_York"
      
      # Health check configuration
      - "docker.auto-update.healthcheck.type=http"
      - "docker.auto-update.healthcheck.endpoint=http://localhost:8080/health"
      - "docker.auto-update.healthcheck.timeout=30s"
```

### Available Labels

| Label | Description | Default |
|-------|-------------|---------|
| `docker.auto-update.enable` | Enable/disable auto-updates | `true` if any label present |
| `docker.auto-update.mode` | Update mode: `auto`, `notify`, `manual` | `notify` |
| `docker.auto-update.version-constraint` | Version constraint (e.g., `~1.2`, `>=1.0.0 <2.0.0`) | `latest` |
| `docker.auto-update.window.days` | Days for updates (e.g., `monday,wednesday` or `*`) | all days |
| `docker.auto-update.window.start` | Window start time (HH:MM) | `00:00` |
| `docker.auto-update.window.end` | Window end time (HH:MM) | `23:59` |
| `docker.auto-update.window.timezone` | Timezone for window | system timezone |
| `docker.auto-update.healthcheck.type` | Health check type: `http`, `tcp`, `command`, `none` | `none` |
| `docker.auto-update.healthcheck.endpoint` | Health check endpoint | - |
| `docker.auto-update.healthcheck.timeout` | Health check timeout | `30s` |
| `docker.auto-update.rollback.enable` | Enable rollback on failure | `true` |
| `docker.auto-update.hook.pre-update` | Command to run before update | - |
| `docker.auto-update.hook.post-update` | Command to run after update | - |

### Global Configuration File

For system-wide settings, use the YAML configuration file:

```yaml
# config/config.yaml
update_interval: "1h"
cleanup_old_images: true
rollback_on_failure: true
label_prefix: "docker.auto-update"

hosts:
  - name: local
    type: socket
    path: /var/run/docker.sock

registries:
  - name: dockerhub
    type: dockerhub
    auth:
      username: ${DOCKERHUB_USERNAME}
      password: ${DOCKERHUB_PASSWORD}

notifications:
  - type: webhook
    url: https://api.example.com/webhooks/docker-updates
    events: [update_available, update_completed, update_failed]
    headers:
      Authorization: "Bearer ${WEBHOOK_TOKEN}"

default_policy:
  update_mode: notify
  version_constraint: "latest"
  rollback_enable: true
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/containers` | List all containers |
| GET | `/api/v1/containers/:id` | Get container details |
| POST | `/api/v1/containers/:id/update` | Trigger manual update |
| GET | `/api/v1/updates/history` | Get update history |
| GET | `/api/v1/updates/queue` | Get queued updates |
| GET | `/api/v1/config` | Get configuration |
| PUT | `/api/v1/config` | Update configuration |
| POST | `/api/v1/webhooks/test` | Test webhook delivery |
| GET | `/api/v1/webhooks/logs` | Get webhook logs |
| GET | `/api/v1/hosts` | List Docker hosts |

## Webhook Events

When webhooks are configured, the following events are sent:

- `update_available` - New image version detected
- `update_started` - Update process initiated
- `update_completed` - Update completed successfully
- `update_failed` - Update failed
- `update_queued` - Update queued due to window restrictions
- `rollback_triggered` - Rollback initiated due to health check failure

### Webhook Payload Example

```json
{
  "event": "update_completed",
  "timestamp": "2024-01-15T10:30:00Z",
  "container": {
    "id": "abc123",
    "name": "my-app",
    "host": "server-01"
  },
  "image": {
    "current": {
      "name": "myapp",
      "tag": "1.2.3",
      "digest": "sha256:abc..."
    },
    "new": {
      "name": "myapp",
      "tag": "1.2.4",
      "digest": "sha256:def..."
    }
  },
  "update": {
    "duration_seconds": 45,
    "status": "success",
    "health_check_passed": true
  }
}
```

## Development

### Building from Source

```bash
# Install dependencies
go mod download

# Build binaries
go build -o bin/dockup-daemon ./cmd/daemon
go build -o bin/dockup-api ./cmd/api

# Run locally
./bin/dockup-daemon --config config/config.yaml
./bin/dockup-api --config config/config.yaml
```

### Running Tests

```bash
go test ./...
```

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Web Dashboard (React)                    │
│              Container Status | Updates | Config             │
└────────────────────────┬────────────────────────────────────┘
                         │ HTTP/WebSocket
┌────────────────────────┴────────────────────────────────────┐
│                    REST API Server (Go)                      │
│         Handles UI requests, config, manual triggers         │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────┴────────────────────────────────────┐
│                  Core Update Engine (Go)                    │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │   Scanner    │  │   Updater    │  │  Notifier    │     │
│  │   Module     │  │   Module     │  │   Module     │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
└────────────────────────┬────────────────────────────────────┘
                         │
         ┌───────────────┼───────────────┐
         │               │               │
    ┌────▼────┐    ┌────▼────┐    ┌────▼────┐
    │ Docker  │    │ Docker  │    │ Docker  │
    │ Host 1  │    │ Host 2  │    │ Host N  │
    └─────────┘    └─────────┘    └─────────┘
```

## License

MIT License - see [LICENSE](LICENSE) for details.

## Contributing

Contributions are welcome! Please read our [Contributing Guide](CONTRIBUTING.md) for details.
