# Webhook Documentation

Dockup can send webhook notifications for various update events. This document describes the webhook format, events, and security features.

## Configuration

Configure webhooks in the global configuration file:

```yaml
notifications:
  - type: webhook
    url: https://api.example.com/webhooks/dockup
    events:
      - update_available
      - update_started
      - update_completed
      - update_failed
      - rollback_triggered
      - update_queued
    headers:
      Authorization: "Bearer ${WEBHOOK_TOKEN}"
      X-Custom-Header: "value"
    timeout: 10s
    retry:
      max_attempts: 3
      backoff: exponential
      initial_delay: 1s
    signature:
      enabled: true
      secret: ${WEBHOOK_SECRET}
      algorithm: hmac-sha256
```

## Events

### update_available

Sent when a new image version is detected.

```json
{
  "event": "update_available",
  "timestamp": "2024-01-15T10:30:00Z",
  "container": {
    "id": "abc123def456",
    "name": "my-app",
    "host": "server-01"
  },
  "image": {
    "current": {
      "name": "myapp",
      "tag": "1.2.3",
      "digest": "sha256:abc123..."
    },
    "new": {
      "tag": "1.2.4",
      "digest": "sha256:def456..."
    }
  },
  "metadata": {
    "update_mode": "auto"
  }
}
```

### update_started

Sent when an update begins.

```json
{
  "event": "update_started",
  "timestamp": "2024-01-15T10:30:00Z",
  "container": {
    "id": "abc123def456",
    "name": "my-app",
    "host": "server-01"
  },
  "image": {
    "current": {
      "name": "myapp",
      "digest": "sha256:abc123..."
    }
  },
  "update": {
    "status": "started"
  }
}
```

### update_completed

Sent when an update completes successfully.

```json
{
  "event": "update_completed",
  "timestamp": "2024-01-15T10:30:45Z",
  "container": {
    "id": "abc123def456",
    "name": "my-app",
    "host": "server-01"
  },
  "image": {
    "current": {
      "name": "myapp",
      "tag": "1.2.3",
      "digest": "sha256:abc123..."
    },
    "new": {
      "name": "myapp:1.2.4",
      "digest": "sha256:def456..."
    }
  },
  "update": {
    "duration_seconds": 45,
    "status": "success",
    "health_check_passed": true
  }
}
```

### update_failed

Sent when an update fails.

```json
{
  "event": "update_failed",
  "timestamp": "2024-01-15T10:30:45Z",
  "container": {
    "id": "abc123def456",
    "name": "my-app",
    "host": "server-01"
  },
  "image": {
    "current": {
      "name": "myapp",
      "digest": "sha256:abc123..."
    }
  },
  "update": {
    "status": "failed",
    "error": "Health check failed after 3 attempts"
  }
}
```

### rollback_triggered

Sent when a rollback is initiated.

```json
{
  "event": "rollback_triggered",
  "timestamp": "2024-01-15T10:31:00Z",
  "container": {
    "id": "abc123def456",
    "name": "my-app",
    "host": "server-01"
  },
  "image": {
    "current": {
      "name": "myapp",
      "digest": "sha256:abc123..."
    }
  },
  "update": {
    "status": "rolled_back",
    "error": "Health check failed"
  }
}
```

### update_queued

Sent when an update is queued due to window restrictions.

```json
{
  "event": "update_queued",
  "timestamp": "2024-01-15T10:30:00Z",
  "container": {
    "id": "abc123def456",
    "name": "my-app",
    "host": "server-01"
  },
  "metadata": {
    "reason": "outside_update_window",
    "next_window": "2024-01-16T02:00:00Z"
  }
}
```

## HTTP Headers

Each webhook request includes these headers:

| Header | Description |
|--------|-------------|
| `Content-Type` | `application/json` |
| `User-Agent` | `Dockup/1.0` |
| `X-Dockup-Event` | Event type (e.g., `update_completed`) |
| `X-Dockup-Delivery` | Unique delivery ID (UUID) |
| `X-Dockup-Signature` | HMAC signature (if enabled) |
| `X-Signature-256` | Alternative signature format |

## Security

### HMAC Signature Verification

When signature verification is enabled, Dockup signs the payload with HMAC-SHA256:

```
X-Dockup-Signature: sha256=<hex-encoded-signature>
```

**Verification in Node.js:**
```javascript
const crypto = require('crypto');

function verifySignature(payload, signature, secret) {
  const expected = crypto
    .createHmac('sha256', secret)
    .update(payload)
    .digest('hex');
  return crypto.timingSafeEqual(
    Buffer.from(signature),
    Buffer.from('sha256=' + expected)
  );
}
```

**Verification in Python:**
```python
import hmac
import hashlib

def verify_signature(payload, signature, secret):
    expected = 'sha256=' + hmac.new(
        secret.encode(),
        payload.encode(),
        hashlib.sha256
    ).hexdigest()
    return hmac.compare_digest(signature, expected)
```

**Verification in Go:**
```go
import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
)

func verifySignature(payload, signature, secret []byte) bool {
    mac := hmac.New(sha256.New, secret)
    mac.Write(payload)
    expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
    return hmac.Equal([]byte(expected), signature)
}
```

### TLS

All webhook calls use HTTPS. Ensure your endpoint has a valid TLS certificate.

### Authentication

Use the `headers` configuration to add authentication:

```yaml
headers:
  Authorization: "Bearer your-token"
  # or
  X-API-Key: "your-api-key"
```

## Retry Logic

Failed webhook deliveries are retried with exponential backoff:

- **Attempt 1**: Immediate
- **Attempt 2**: After 1s
- **Attempt 3**: After 2s
- **Attempt 4**: After 4s

Configure retry behavior:

```yaml
retry:
  max_attempts: 5
  backoff: exponential  # or "linear", "constant"
  initial_delay: 1s
```

## Response Handling

- **2xx**: Delivery successful
- **4xx**: Client error, no retry
- **5xx**: Server error, will retry

## Testing

Use the API to test webhook delivery:

```bash
curl -X POST http://localhost:8080/api/v1/webhooks/test \
  -H "Content-Type: application/json" \
  -d '{"url": "https://your-webhook.com/endpoint"}'
```

Or use the web dashboard's webhook testing feature.

## Integration Examples

### Slack

```yaml
- type: slack
  webhook_url: https://hooks.slack.com/services/XXX/YYY/ZZZ
  levels: [major, minor]
```

### Discord

```yaml
- type: discord
  webhook_url: https://discord.com/api/webhooks/XXX/YYY
```

### Generic Webhook

```yaml
- type: webhook
  url: https://api.pagerduty.com/generic/...
  headers:
    Authorization: "Token token=XXX"
  events: [update_failed, rollback_triggered]
```
