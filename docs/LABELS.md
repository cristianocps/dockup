# Label Reference

Dockup uses Docker container labels for per-container configuration. This document provides a complete reference of all available labels.

## Label Prefix

All labels use the prefix `docker.auto-update.` by default. This can be changed in the global configuration.

## Core Labels

| Label | Type | Default | Description |
|-------|------|---------|-------------|
| `enable` | bool | `true` | Enable/disable auto-updates for this container |
| `mode` | string | `notify` | Update mode: `auto`, `notify`, or `manual` |
| `version-constraint` | string | `latest` | Version constraint for updates |
| `registry` | string | - | Registry name from global config |

### Update Modes

- **auto**: Automatically update when new versions are available
- **notify**: Only send notifications, don't auto-update
- **manual**: Only show in dashboard, no automatic actions

### Version Constraints

- `latest` - Always update to latest
- `~1.2` - Only patch updates (1.2.x)
- `^1.0` - Minor and patch updates (1.x.x)
- `>=1.0.0 <2.0.0` - Range constraint
- `1.2.3` - Exact version only

## Update Window Labels

| Label | Type | Default | Description |
|-------|------|---------|-------------|
| `window.days` | list | `*` | Days when updates are allowed |
| `window.start` | time | `00:00` | Window start time (HH:MM) |
| `window.end` | time | `23:59` | Window end time (HH:MM) |
| `window.timezone` | string | Local | Timezone for window |

### Day Values

- Full names: `monday`, `tuesday`, `wednesday`, `thursday`, `friday`, `saturday`, `sunday`
- Short names: `mon`, `tue`, `wed`, `thu`, `fri`, `sat`, `sun`
- Wildcard: `*` (all days)

### Multiple Windows

Use numbered suffixes for multiple windows:

```yaml
- "docker.auto-update.window.1.days=monday,tuesday,wednesday,thursday,friday"
- "docker.auto-update.window.1.start=02:00"
- "docker.auto-update.window.1.end=04:00"
- "docker.auto-update.window.2.days=saturday,sunday"
- "docker.auto-update.window.2.start=00:00"
- "docker.auto-update.window.2.end=23:59"
```

## Health Check Labels

| Label | Type | Default | Description |
|-------|------|---------|-------------|
| `healthcheck.type` | string | `none` | Type: `http`, `tcp`, `command`, `none` |
| `healthcheck.endpoint` | string | - | Check endpoint or command |
| `healthcheck.timeout` | duration | `30s` | Check timeout |
| `healthcheck.interval` | duration | `10s` | Interval between retries |
| `healthcheck.retries` | int | `3` | Retries before rollback |

### Health Check Types

**HTTP:**
```yaml
- "docker.auto-update.healthcheck.type=http"
- "docker.auto-update.healthcheck.endpoint=http://localhost:8080/health"
```

**TCP:**
```yaml
- "docker.auto-update.healthcheck.type=tcp"
- "docker.auto-update.healthcheck.endpoint=localhost:8080"
```

**Command:**
```yaml
- "docker.auto-update.healthcheck.type=command"
- "docker.auto-update.healthcheck.endpoint=/app/healthcheck.sh"
```

## Lifecycle Hook Labels

| Label | Type | Description |
|-------|------|-------------|
| `hook.pre-update` | string | Command to run before update |
| `hook.post-update` | string | Command to run after update |
| `hook.pre-stop` | string | Command to run before stopping |

### Example

```yaml
- "docker.auto-update.hook.pre-update=/scripts/backup.sh"
- "docker.auto-update.hook.post-update=/scripts/notify-team.sh"
```

## Notification Labels

| Label | Type | Default | Description |
|-------|------|---------|-------------|
| `notify.levels` | list | `major,minor,patch` | Severity levels to notify |
| `notify.webhook` | string | - | Custom webhook URL |

### Notification Levels

- `major` - Major version updates (1.x → 2.x)
- `minor` - Minor version updates (1.1 → 1.2)
- `patch` - Patch version updates (1.1.1 → 1.1.2)

## Rollback Labels

| Label | Type | Default | Description |
|-------|------|---------|-------------|
| `rollback.enable` | bool | `true` | Enable automatic rollback |
| `rollback.on-health-failure` | bool | `true` | Rollback on health check failure |

## Complete Example

```yaml
version: '3.8'

services:
  webapp:
    image: myapp:1.2.3
    labels:
      # Core settings
      - "docker.auto-update.enable=true"
      - "docker.auto-update.mode=auto"
      - "docker.auto-update.version-constraint=~1.2"
      
      # Update windows
      - "docker.auto-update.window.days=monday,tuesday,wednesday,thursday,friday"
      - "docker.auto-update.window.start=02:00"
      - "docker.auto-update.window.end=04:00"
      - "docker.auto-update.window.timezone=America/New_York"
      
      # Health check
      - "docker.auto-update.healthcheck.type=http"
      - "docker.auto-update.healthcheck.endpoint=http://localhost:8080/health"
      - "docker.auto-update.healthcheck.timeout=30s"
      - "docker.auto-update.healthcheck.interval=10s"
      - "docker.auto-update.healthcheck.retries=3"
      
      # Hooks
      - "docker.auto-update.hook.pre-update=/scripts/backup.sh"
      - "docker.auto-update.hook.post-update=/scripts/verify.sh"
      
      # Notifications
      - "docker.auto-update.notify.levels=major,minor"
      
      # Rollback
      - "docker.auto-update.rollback.enable=true"
      - "docker.auto-update.rollback.on-health-failure=true"
```

## Docker Run Example

```bash
docker run -d \
  --name myapp \
  --label "docker.auto-update.enable=true" \
  --label "docker.auto-update.mode=auto" \
  --label "docker.auto-update.version-constraint=~1.2" \
  --label "docker.auto-update.window.days=*" \
  --label "docker.auto-update.window.start=02:00" \
  --label "docker.auto-update.window.end=04:00" \
  --label "docker.auto-update.healthcheck.type=http" \
  --label "docker.auto-update.healthcheck.endpoint=http://localhost:8080/health" \
  myapp:1.2.3
```
