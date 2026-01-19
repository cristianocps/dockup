// Package hooks provides lifecycle hook execution for containers.
package hooks

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/config"
	"github.com/docker-automation/dockup/internal/docker"
)

// Manager manages lifecycle hooks for containers
type Manager struct {
	log            *logrus.Logger
	defaultTimeout time.Duration
}

// NewManager creates a new hook manager
func NewManager(log *logrus.Logger) *Manager {
	return &Manager{
		log:            log,
		defaultTimeout: 60 * time.Second,
	}
}

// HookType represents the type of lifecycle hook
type HookType string

const (
	HookPreUpdate  HookType = "pre-update"
	HookPostUpdate HookType = "post-update"
	HookPreStop    HookType = "pre-stop"
)

// HookResult represents the result of a hook execution
type HookResult struct {
	Hook      HookType      `json:"hook"`
	Command   string        `json:"command"`
	ExitCode  int           `json:"exit_code"`
	Output    string        `json:"output"`
	Duration  time.Duration `json:"duration"`
	Success   bool          `json:"success"`
	Error     string        `json:"error,omitempty"`
}

// Run executes a lifecycle hook
func (m *Manager) Run(
	ctx context.Context,
	client *docker.Client,
	containerID string,
	hookType HookType,
	command string,
) *HookResult {
	result := &HookResult{
		Hook:    hookType,
		Command: command,
	}

	if command == "" {
		result.Success = true
		return result
	}

	log := m.log.WithFields(logrus.Fields{
		"container": containerID,
		"hook":      hookType,
	})

	log.Infof("Running hook: %s", command)
	startTime := time.Now()

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, m.defaultTimeout)
	defer cancel()

	// Execute command in container
	exitCode, output, err := client.ExecInContainer(ctx, containerID, []string{"sh", "-c", command})
	result.Duration = time.Since(startTime)
	result.ExitCode = exitCode
	result.Output = output

	if err != nil {
		result.Error = err.Error()
		log.Errorf("Hook execution failed: %v", err)
		return result
	}

	if exitCode != 0 {
		result.Error = fmt.Sprintf("hook exited with code %d", exitCode)
		log.Warnf("Hook exited with non-zero code: %d", exitCode)
		return result
	}

	result.Success = true
	log.Infof("Hook completed successfully in %v", result.Duration)
	return result
}

// RunAll executes all configured hooks for a hook type
func (m *Manager) RunAll(
	ctx context.Context,
	client *docker.Client,
	containerID string,
	hooks *config.HooksConfig,
	hookType HookType,
) *HookResult {
	var command string

	switch hookType {
	case HookPreUpdate:
		command = hooks.PreUpdate
	case HookPostUpdate:
		command = hooks.PostUpdate
	case HookPreStop:
		command = hooks.PreStop
	}

	if command == "" {
		return &HookResult{
			Hook:    hookType,
			Success: true,
		}
	}

	return m.Run(ctx, client, containerID, hookType, command)
}

// ValidateHook validates a hook command
func ValidateHook(command string) error {
	if command == "" {
		return nil
	}

	// Basic validation - check for dangerous patterns
	dangerous := []string{
		"rm -rf /",
		"dd if=/dev/zero",
		"mkfs",
		"> /dev/sda",
	}

	cmdLower := strings.ToLower(command)
	for _, pattern := range dangerous {
		if strings.Contains(cmdLower, pattern) {
			return fmt.Errorf("hook contains potentially dangerous command pattern: %s", pattern)
		}
	}

	return nil
}

// HookExecutor provides a simple interface for hook execution
type HookExecutor struct {
	manager *Manager
	client  *docker.Client
}

// NewExecutor creates a new hook executor
func NewExecutor(manager *Manager, client *docker.Client) *HookExecutor {
	return &HookExecutor{
		manager: manager,
		client:  client,
	}
}

// PreUpdate runs pre-update hook
func (e *HookExecutor) PreUpdate(ctx context.Context, containerID string, command string) *HookResult {
	return e.manager.Run(ctx, e.client, containerID, HookPreUpdate, command)
}

// PostUpdate runs post-update hook
func (e *HookExecutor) PostUpdate(ctx context.Context, containerID string, command string) *HookResult {
	return e.manager.Run(ctx, e.client, containerID, HookPostUpdate, command)
}

// PreStop runs pre-stop hook
func (e *HookExecutor) PreStop(ctx context.Context, containerID string, command string) *HookResult {
	return e.manager.Run(ctx, e.client, containerID, HookPreStop, command)
}

// SetTimeout sets the default timeout for hook execution
func (m *Manager) SetTimeout(timeout time.Duration) {
	m.defaultTimeout = timeout
}
