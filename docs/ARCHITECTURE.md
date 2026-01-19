# Dockup Architecture

## Overview

Dockup is a Docker container auto-update system built with a modular, layered architecture. This document describes the system design, components, and how they interact.

## System Architecture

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
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │   Registry   │  │   Rollback   │  │   Health     │     │
│  │   Client     │  │   Manager    │  │   Checker    │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │   Scheduler  │  │   Update     │  │   Policy     │     │
│  │   & Windows  │  │   Queue      │  │   Engine     │     │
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

## Core Components

### 1. Scanner Module

The Scanner is responsible for discovering and monitoring containers:

- **Container Discovery**: Lists containers from Docker hosts
- **Label Extraction**: Parses auto-update labels from containers
- **Image Version Detection**: Compares running images with registry versions
- **Caching**: Maintains an in-memory cache of container states

### 2. Policy Engine

The Policy Engine decides whether updates should proceed:

- **Version Constraints**: Evaluates semantic versioning rules
- **Update Windows**: Checks time-based update schedules
- **Mode Evaluation**: Determines action based on mode (auto/notify/manual)
- **Decision Making**: Returns structured decisions with reasons

### 3. Updater Module

The Updater executes container updates:

- **Image Pull**: Downloads new images from registries
- **Container Recreation**: Stops, removes, and recreates containers
- **Configuration Preservation**: Maintains ports, volumes, networks
- **Step Tracking**: Records each step for observability

### 4. Rollback Manager

Handles recovery from failed updates:

- **State Capture**: Saves container state before updates
- **Automatic Rollback**: Reverts on health check failure
- **Manual Rollback**: Supports manual rollback triggers

### 5. Health Checker

Validates container health after updates:

- **HTTP Checks**: Verifies HTTP endpoints
- **TCP Checks**: Tests TCP connectivity
- **Command Checks**: Executes health commands in containers
- **Retry Logic**: Supports configurable retries

### 6. Notifier Module

Sends notifications for update events:

- **Multi-Channel**: Webhook, Slack, Discord, Email
- **Event Types**: Available, started, completed, failed, etc.
- **Retry Logic**: Exponential backoff for failed deliveries
- **HMAC Signatures**: Secure webhook payloads

### 7. Update Queue

Manages updates waiting for their window:

- **Queue Management**: Add, remove, list items
- **Window Monitoring**: Checks when windows open
- **Priority Handling**: Supports update prioritization

### 8. Scheduler

Handles cron-like scheduling:

- **Task Scheduling**: Cron expression support
- **Window Monitoring**: Watches for update windows
- **Periodic Scans**: Configurable scan intervals

## Data Flow

### Update Detection Flow

```
1. Scheduler triggers scan
2. Scanner lists containers from Docker hosts
3. For each container:
   a. Parse labels for configuration
   b. Query registry for latest image
   c. Compare digests
   d. Mark update availability
4. Cache updated container states
5. Notify observers of changes
```

### Update Execution Flow

```
1. Policy Engine evaluates container
2. If ShouldUpdate:
   a. Save rollback info
   b. Run pre-update hooks
   c. Pull new image
   d. Stop container
   e. Remove container
   f. Create new container
   g. Start container
   h. Run health checks
   i. Run post-update hooks
3. If health check fails:
   a. Stop new container
   b. Execute rollback
4. Send notifications
5. Update history in database
```

## Configuration Priority

Configuration follows a layered approach:

1. **Container Labels** (highest priority)
2. **Global Config File**
3. **Environment Variables**
4. **Built-in Defaults** (lowest priority)

## Database Schema

### Update History
- Tracks all update attempts
- Records success/failure status
- Stores timing information

### Webhook Logs
- Records webhook deliveries
- Tracks retry attempts
- Stores response data

### Container States
- Caches container information
- Tracks update availability
- Stores last check times

### Queue Items
- Pending updates
- Window information
- Retry counts

## API Design

The REST API follows these principles:

- **RESTful**: Standard HTTP methods and status codes
- **JSON**: All responses in JSON format
- **Versioned**: API version in URL (`/api/v1/`)
- **Authenticated**: Support for API keys (future)

## Security Considerations

### Docker Socket Access
- Read-only where possible
- Minimal required permissions

### Webhook Security
- HMAC signature verification
- TLS for all webhook calls
- Authentication headers

### Configuration
- Environment variable expansion
- Secrets not logged

## Scalability

### Single Host Mode
- SQLite database
- In-process scanning
- Direct Docker socket

### Multi-Host Mode
- PostgreSQL database
- Agent-based architecture
- Central orchestrator

## Extensibility

### Adding Registry Types
1. Implement `Registry` interface
2. Register in factory

### Adding Notification Channels
1. Implement `Channel` interface
2. Register in factory

### Adding Health Check Types
1. Add check function
2. Register in checker
