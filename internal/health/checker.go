// Package health provides health check functionality for containers.
package health

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/config"
	"github.com/docker-automation/dockup/internal/docker"
)

// Checker performs health checks on containers
type Checker struct {
	log *logrus.Logger
}

// NewChecker creates a new health checker
func NewChecker(log *logrus.Logger) *Checker {
	return &Checker{log: log}
}

// CheckResult represents the result of a health check
type CheckResult struct {
	Healthy   bool          `json:"healthy"`
	Type      string        `json:"type"`
	Duration  time.Duration `json:"duration"`
	Attempts  int           `json:"attempts"`
	Error     string        `json:"error,omitempty"`
	Details   string        `json:"details,omitempty"`
}

// Check performs a health check on a container
func (c *Checker) Check(
	ctx context.Context,
	client *docker.Client,
	containerID string,
	cfg *config.HealthCheckConfig,
) *CheckResult {
	result := &CheckResult{
		Type: cfg.Type,
	}

	if cfg.Type == "none" {
		result.Healthy = true
		return result
	}

	retries := cfg.Retries
	if retries == 0 {
		retries = 3
	}

	interval := cfg.Interval
	if interval == 0 {
		interval = 10 * time.Second
	}

	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	startTime := time.Now()
	var lastErr error

	for i := 0; i < retries; i++ {
		result.Attempts = i + 1

		if i > 0 {
			select {
			case <-ctx.Done():
				result.Error = "context cancelled"
				return result
			case <-time.After(interval):
			}
		}

		var err error
		switch cfg.Type {
		case "http":
			err = c.checkHTTP(ctx, cfg.Endpoint, timeout)
		case "tcp":
			err = c.checkTCP(ctx, cfg.Endpoint, timeout)
		case "command":
			err = c.checkCommand(ctx, client, containerID, cfg.Endpoint, timeout)
		default:
			err = fmt.Errorf("unknown health check type: %s", cfg.Type)
		}

		if err == nil {
			result.Healthy = true
			result.Duration = time.Since(startTime)
			return result
		}

		lastErr = err
		c.log.WithFields(logrus.Fields{
			"container": containerID,
			"attempt":   i + 1,
			"type":      cfg.Type,
		}).Warnf("Health check failed: %v", err)
	}

	result.Duration = time.Since(startTime)
	if lastErr != nil {
		result.Error = lastErr.Error()
	}

	return result
}

// checkHTTP performs an HTTP health check
func (c *Checker) checkHTTP(ctx context.Context, endpoint string, timeout time.Duration) error {
	client := &http.Client{
		Timeout: timeout,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unhealthy status code: %d", resp.StatusCode)
	}

	return nil
}

// checkTCP performs a TCP health check
func (c *Checker) checkTCP(ctx context.Context, address string, timeout time.Duration) error {
	dialer := &net.Dialer{Timeout: timeout}

	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("TCP connection failed: %w", err)
	}
	defer conn.Close()

	return nil
}

// checkCommand executes a command inside the container for health check
func (c *Checker) checkCommand(
	ctx context.Context,
	client *docker.Client,
	containerID string,
	command string,
	timeout time.Duration,
) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	exitCode, output, err := client.ExecInContainer(ctx, containerID, []string{"sh", "-c", command})
	if err != nil {
		return fmt.Errorf("command execution failed: %w", err)
	}

	if exitCode != 0 {
		return fmt.Errorf("command exited with code %d: %s", exitCode, output)
	}

	return nil
}

// BatchCheck performs health checks on multiple containers
func (c *Checker) BatchCheck(
	ctx context.Context,
	client *docker.Client,
	checks []ContainerHealthCheck,
) []*ContainerCheckResult {
	results := make([]*ContainerCheckResult, len(checks))

	for i, check := range checks {
		result := c.Check(ctx, client, check.ContainerID, check.Config)
		results[i] = &ContainerCheckResult{
			ContainerID:   check.ContainerID,
			ContainerName: check.ContainerName,
			Result:        result,
		}
	}

	return results
}

// ContainerHealthCheck represents a health check request for a container
type ContainerHealthCheck struct {
	ContainerID   string
	ContainerName string
	Config        *config.HealthCheckConfig
}

// ContainerCheckResult represents the result of a container health check
type ContainerCheckResult struct {
	ContainerID   string       `json:"container_id"`
	ContainerName string       `json:"container_name"`
	Result        *CheckResult `json:"result"`
}

// WaitForHealthy waits for a container to become healthy
func (c *Checker) WaitForHealthy(
	ctx context.Context,
	client *docker.Client,
	containerID string,
	cfg *config.HealthCheckConfig,
	maxWait time.Duration,
) error {
	if cfg.Type == "none" {
		return nil
	}

	deadline := time.Now().Add(maxWait)
	interval := cfg.Interval
	if interval == 0 {
		interval = 5 * time.Second
	}

	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for container to become healthy")
		}

		result := c.Check(ctx, client, containerID, cfg)
		if result.Healthy {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

// DefaultHealthCheckConfig returns default health check configuration
func DefaultHealthCheckConfig() *config.HealthCheckConfig {
	return &config.HealthCheckConfig{
		Type:     "none",
		Timeout:  30 * time.Second,
		Interval: 10 * time.Second,
		Retries:  3,
	}
}
