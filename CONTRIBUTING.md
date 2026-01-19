# Contributing to Dockup

Thank you for your interest in contributing to Dockup! This document provides guidelines and instructions for contributing.

## Getting Started

### Prerequisites

- Go 1.22 or later
- Node.js 18+ (for frontend development)
- Docker and Docker Compose
- Make (optional, but recommended)

### Setting Up the Development Environment

1. Clone the repository:
```bash
git clone https://github.com/docker-automation/dockup.git
cd dockup
```

2. Install Go dependencies:
```bash
go mod download
```

3. Install frontend dependencies:
```bash
cd web && npm install
```

4. Copy the example configuration:
```bash
cp config/config.example.yaml config/config.yaml
```

### Running in Development Mode

**Backend (Daemon):**
```bash
make dev-daemon
```

**Backend (API Server):**
```bash
make dev-api
```

**Frontend:**
```bash
make dev-frontend
```

## Code Structure

```
.
├── cmd/                    # Application entry points
│   ├── daemon/            # Main daemon
│   └── api/               # API server
├── internal/              # Private packages
│   ├── config/            # Configuration management
│   ├── docker/            # Docker client wrapper
│   ├── scanner/           # Container scanning
│   ├── policy/            # Update policy engine
│   ├── updater/           # Update execution
│   ├── notifier/          # Notifications
│   ├── database/          # Database layer
│   └── ...
├── pkg/                   # Public packages
│   └── registry/          # Registry clients
├── web/                   # Frontend application
│   ├── src/
│   └── ...
└── tests/                 # Test files
    ├── unit/
    └── integration/
```

## Development Guidelines

### Code Style

- Follow Go best practices and idioms
- Use `gofmt` and `goimports` for formatting
- Run `golangci-lint` before committing
- Keep functions small and focused
- Write clear comments for exported types and functions

### Commits

- Use clear, descriptive commit messages
- Follow conventional commits format:
  - `feat:` for new features
  - `fix:` for bug fixes
  - `docs:` for documentation
  - `test:` for tests
  - `refactor:` for refactoring
  - `chore:` for maintenance

### Pull Requests

1. Create a feature branch from `main`
2. Make your changes with appropriate tests
3. Run tests locally: `make test`
4. Run linter: `make lint`
5. Update documentation if needed
6. Submit a pull request

### Testing

- Write unit tests for new functionality
- Write integration tests for Docker interactions
- Aim for good test coverage
- Run tests before submitting PRs

```bash
# Unit tests
make test

# Integration tests (requires Docker)
make test-integration

# All tests with coverage
make test-coverage
```

## Adding Features

### Adding a New Notification Channel

1. Create a new file in `internal/notifier/`
2. Implement the `Channel` interface
3. Add the channel type to the factory in `notifier.go`
4. Update configuration examples
5. Add tests

### Adding a New Registry Type

1. Create a new file in `pkg/registry/`
2. Implement the `Registry` interface
3. Add the registry type to the factory
4. Update configuration examples
5. Add tests

## Reporting Issues

When reporting issues, please include:

- Dockup version
- Go version
- Operating system
- Docker version
- Steps to reproduce
- Expected vs actual behavior
- Relevant logs (sanitized)

## Feature Requests

Feature requests are welcome! Please:

- Check existing issues first
- Describe the use case clearly
- Explain the expected behavior
- Consider implementation complexity

## License

By contributing to Dockup, you agree that your contributions will be licensed under the MIT License.
