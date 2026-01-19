// Package updater provides container update execution logic.
package updater

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/config"
	"github.com/docker-automation/dockup/internal/docker"
	"github.com/docker-automation/dockup/internal/models"
)

// Updater handles container update operations
type Updater struct {
	dockerClients map[string]*docker.Client
	config        *config.Config
	log           *logrus.Logger

	// Rollback manager
	rollbackMgr *RollbackManager

	// Active updates
	activeUpdates map[string]*UpdateOperation
	activeMu      sync.RWMutex
}

// NewUpdater creates a new updater instance
func NewUpdater(
	dockerClients map[string]*docker.Client,
	cfg *config.Config,
	log *logrus.Logger,
) *Updater {
	return &Updater{
		dockerClients: dockerClients,
		config:        cfg,
		log:           log,
		rollbackMgr:   NewRollbackManager(log),
		activeUpdates: make(map[string]*UpdateOperation),
	}
}

// UpdateOperation represents an in-progress update
type UpdateOperation struct {
	ID          string              `json:"id"`
	Container   *models.Container   `json:"container"`
	Status      UpdateStatus        `json:"status"`
	StartedAt   time.Time           `json:"started_at"`
	CompletedAt time.Time           `json:"completed_at,omitempty"`
	Error       string              `json:"error,omitempty"`
	OldImageID  string              `json:"old_image_id"`
	NewImageID  string              `json:"new_image_id"`
	Rollback    *RollbackInfo       `json:"rollback,omitempty"`
	Steps       []UpdateStep        `json:"steps"`
}

// UpdateStep represents a step in the update process
type UpdateStep struct {
	Name        string        `json:"name"`
	Status      UpdateStatus  `json:"status"`
	StartedAt   time.Time     `json:"started_at"`
	CompletedAt time.Time     `json:"completed_at,omitempty"`
	Duration    time.Duration `json:"duration,omitempty"`
	Error       string        `json:"error,omitempty"`
}

// UpdateStatus represents the status of an update operation
type UpdateStatus string

const (
	StatusPending    UpdateStatus = "pending"
	StatusInProgress UpdateStatus = "in_progress"
	StatusCompleted  UpdateStatus = "completed"
	StatusFailed     UpdateStatus = "failed"
	StatusRolledBack UpdateStatus = "rolled_back"
)

// UpdateResult represents the result of an update operation
type UpdateResult struct {
	Success       bool          `json:"success"`
	Container     string        `json:"container"`
	Host          string        `json:"host"`
	OldImage      string        `json:"old_image"`
	NewImage      string        `json:"new_image"`
	Duration      time.Duration `json:"duration"`
	Error         string        `json:"error,omitempty"`
	RolledBack    bool          `json:"rolled_back"`
	HealthPassed  bool          `json:"health_passed"`
}

// Update performs an update on a container
func (u *Updater) Update(ctx context.Context, container *models.Container) (*UpdateResult, error) {
	log := u.log.WithFields(logrus.Fields{
		"container": container.Name,
		"host":      container.HostName,
		"image":     container.Image,
	})

	// Get Docker client for the host
	client, ok := u.dockerClients[container.HostName]
	if !ok {
		return nil, fmt.Errorf("no Docker client for host: %s", container.HostName)
	}

	// Create update operation
	op := &UpdateOperation{
		ID:         fmt.Sprintf("%s-%d", container.UniqueID(), time.Now().Unix()),
		Container:  container,
		Status:     StatusInProgress,
		StartedAt:  time.Now(),
		OldImageID: container.ImageID,
	}

	u.activeMu.Lock()
	u.activeUpdates[op.ID] = op
	u.activeMu.Unlock()

	defer func() {
		u.activeMu.Lock()
		delete(u.activeUpdates, op.ID)
		u.activeMu.Unlock()
	}()

	result := &UpdateResult{
		Container: container.Name,
		Host:      container.HostName,
		OldImage:  container.Image,
	}

	// Step 1: Run pre-update hook
	if container.Config != nil && container.Config.Hooks.PreUpdate != "" {
		step := u.runStep(op, "pre-update-hook", func() error {
			return u.runHook(ctx, client, container.ID, container.Config.Hooks.PreUpdate)
		})
		if step.Error != "" {
			op.Status = StatusFailed
			op.Error = step.Error
			result.Error = step.Error
			return result, fmt.Errorf("pre-update hook failed: %s", step.Error)
		}
	}

	// Step 2: Pull new image
	newImageRef := container.Image
	if container.LatestImage != nil && container.LatestImage.Tag != "" {
		newImageRef = container.ImageRef.FullName() + ":" + container.LatestImage.Tag
	}

	step := u.runStep(op, "pull-image", func() error {
		return client.PullImage(ctx, newImageRef, nil)
	})
	if step.Error != "" {
		op.Status = StatusFailed
		op.Error = step.Error
		result.Error = step.Error
		return result, fmt.Errorf("failed to pull image: %s", step.Error)
	}

	// Save rollback info
	rollbackInfo, err := u.rollbackMgr.SaveRollbackInfo(ctx, client, container)
	if err != nil {
		log.Warnf("Failed to save rollback info: %v", err)
	} else {
		op.Rollback = rollbackInfo
	}

	// Step 3: Stop the container
	if container.Config != nil && container.Config.Hooks.PreStop != "" {
		u.runStep(op, "pre-stop-hook", func() error {
			return u.runHook(ctx, client, container.ID, container.Config.Hooks.PreStop)
		})
	}

	step = u.runStep(op, "stop-container", func() error {
		timeout := 30
		return client.StopContainer(ctx, container.ID, &timeout)
	})
	if step.Error != "" {
		op.Status = StatusFailed
		op.Error = step.Error
		result.Error = step.Error
		return result, fmt.Errorf("failed to stop container: %s", step.Error)
	}

	// Step 4: Remove the old container
	step = u.runStep(op, "remove-container", func() error {
		return client.RemoveContainer(ctx, container.ID)
	})
	if step.Error != "" {
		op.Status = StatusFailed
		op.Error = step.Error
		result.Error = step.Error
		// Try to start the old container
		if rollbackInfo != nil {
			u.rollbackMgr.Rollback(ctx, client, rollbackInfo)
		}
		return result, fmt.Errorf("failed to remove container: %s", step.Error)
	}

	// Step 5: Create new container with same configuration
	var newContainerID string
	step = u.runStep(op, "create-container", func() error {
		cfg, hostCfg := u.buildContainerConfig(container, newImageRef)
		var err error
		newContainerID, err = client.CreateContainer(ctx, container.Name, cfg, hostCfg)
		return err
	})
	if step.Error != "" {
		op.Status = StatusFailed
		op.Error = step.Error
		result.Error = step.Error
		// Try rollback
		if rollbackInfo != nil {
			u.rollbackMgr.Rollback(ctx, client, rollbackInfo)
			result.RolledBack = true
		}
		return result, fmt.Errorf("failed to create container: %s", step.Error)
	}

	// Step 6: Start the new container
	step = u.runStep(op, "start-container", func() error {
		return client.StartContainer(ctx, newContainerID)
	})
	if step.Error != "" {
		op.Status = StatusFailed
		op.Error = step.Error
		result.Error = step.Error
		// Try rollback
		if rollbackInfo != nil {
			u.rollbackMgr.Rollback(ctx, client, rollbackInfo)
			result.RolledBack = true
		}
		return result, fmt.Errorf("failed to start container: %s", step.Error)
	}

	// Step 7: Health check
	if container.Config != nil && container.Config.HealthCheck.Type != "none" {
		step = u.runStep(op, "health-check", func() error {
			return u.performHealthCheck(ctx, client, newContainerID, container.Config)
		})
		if step.Error != "" {
			log.Warnf("Health check failed: %s", step.Error)
			
			// Rollback if configured
			if container.Config.Rollback.OnHealthFailure && rollbackInfo != nil {
				log.Info("Rolling back due to health check failure")
				client.StopContainer(ctx, newContainerID, nil)
				client.RemoveContainer(ctx, newContainerID)
				if err := u.rollbackMgr.Rollback(ctx, client, rollbackInfo); err != nil {
					log.Errorf("Rollback failed: %v", err)
				}
				op.Status = StatusRolledBack
				result.RolledBack = true
				result.Error = "Rolled back due to health check failure"
				return result, fmt.Errorf("health check failed, rolled back")
			}
		} else {
			result.HealthPassed = true
		}
	}

	// Step 8: Post-update hook
	if container.Config != nil && container.Config.Hooks.PostUpdate != "" {
		u.runStep(op, "post-update-hook", func() error {
			return u.runHook(ctx, client, newContainerID, container.Config.Hooks.PostUpdate)
		})
	}

	// Step 9: Cleanup old image
	if u.config.CleanupOldImages && container.ImageID != "" {
		u.runStep(op, "cleanup-old-image", func() error {
			return client.RemoveImage(ctx, container.ImageID, false)
		})
	}

	// Complete
	op.Status = StatusCompleted
	op.CompletedAt = time.Now()
	op.NewImageID = newImageRef

	result.Success = true
	result.NewImage = newImageRef
	result.Duration = time.Since(op.StartedAt)

	log.Infof("Update completed successfully in %v", result.Duration)

	return result, nil
}

// runStep executes a step and records the result
func (u *Updater) runStep(op *UpdateOperation, name string, fn func() error) *UpdateStep {
	step := &UpdateStep{
		Name:      name,
		Status:    StatusInProgress,
		StartedAt: time.Now(),
	}
	op.Steps = append(op.Steps, *step)

	err := fn()
	step.CompletedAt = time.Now()
	step.Duration = step.CompletedAt.Sub(step.StartedAt)

	if err != nil {
		step.Status = StatusFailed
		step.Error = err.Error()
		u.log.WithField("step", name).Errorf("Step failed: %v", err)
	} else {
		step.Status = StatusCompleted
		u.log.WithField("step", name).Debugf("Step completed in %v", step.Duration)
	}

	// Update the step in the operation
	op.Steps[len(op.Steps)-1] = *step

	return step
}

// runHook executes a hook command in a container
func (u *Updater) runHook(ctx context.Context, client *docker.Client, containerID, cmd string) error {
	exitCode, output, err := client.ExecInContainer(ctx, containerID, []string{"sh", "-c", cmd})
	if err != nil {
		return fmt.Errorf("hook execution failed: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("hook exited with code %d: %s", exitCode, output)
	}
	return nil
}

// performHealthCheck performs a health check on the container
func (u *Updater) performHealthCheck(ctx context.Context, client *docker.Client, containerID string, cfg *config.ContainerLabels) error {
	retries := cfg.HealthCheck.Retries
	if retries == 0 {
		retries = 3
	}

	interval := cfg.HealthCheck.Interval
	if interval == 0 {
		interval = 10 * time.Second
	}

	for i := 0; i < retries; i++ {
		if i > 0 {
			time.Sleep(interval)
		}

		var err error
		switch cfg.HealthCheck.Type {
		case "http":
			err = client.HealthCheck(ctx, cfg.HealthCheck.Endpoint, cfg.HealthCheck.Timeout)
		case "tcp":
			// TODO: Implement TCP health check
			err = nil
		case "command":
			exitCode, _, execErr := client.ExecInContainer(ctx, containerID, []string{"sh", "-c", cfg.HealthCheck.Endpoint})
			if execErr != nil {
				err = execErr
			} else if exitCode != 0 {
				err = fmt.Errorf("health check command exited with code %d", exitCode)
			}
		}

		if err == nil {
			return nil
		}

		u.log.WithField("attempt", i+1).Warnf("Health check failed: %v", err)
	}

	return fmt.Errorf("health check failed after %d attempts", retries)
}

// buildContainerConfig builds container configuration from the old container
func (u *Updater) buildContainerConfig(c *models.Container, newImage string) (*container.Config, *container.HostConfig) {
	// Build container config
	cfg := &container.Config{
		Image:  newImage,
		Env:    c.Env,
		Labels: c.Labels,
	}

	// Build host config
	hostCfg := &container.HostConfig{}

	// Restore mounts
	for _, m := range c.Mounts {
		// Convert to mount format
		// This is simplified - full implementation would need more details
	}

	// Restore networks
	// This would need to be handled separately with network connect

	return cfg, hostCfg
}

// GetActiveUpdates returns currently active updates
func (u *Updater) GetActiveUpdates() []*UpdateOperation {
	u.activeMu.RLock()
	defer u.activeMu.RUnlock()

	ops := make([]*UpdateOperation, 0, len(u.activeUpdates))
	for _, op := range u.activeUpdates {
		ops = append(ops, op)
	}
	return ops
}

// IsUpdating checks if a container is currently being updated
func (u *Updater) IsUpdating(containerID string) bool {
	u.activeMu.RLock()
	defer u.activeMu.RUnlock()

	for _, op := range u.activeUpdates {
		if op.Container.ID == containerID {
			return true
		}
	}
	return false
}

// BatchUpdate updates multiple containers
func (u *Updater) BatchUpdate(ctx context.Context, containers []*models.Container) []*UpdateResult {
	results := make([]*UpdateResult, len(containers))

	for i, c := range containers {
		result, err := u.Update(ctx, c)
		if err != nil {
			if result == nil {
				result = &UpdateResult{
					Container: c.Name,
					Host:      c.HostName,
					OldImage:  c.Image,
					Error:     err.Error(),
				}
			}
		}
		results[i] = result
	}

	return results
}

// UpdateWithAuth performs an update with registry authentication
func (u *Updater) UpdateWithAuth(ctx context.Context, container *models.Container, auth *types.AuthConfig) (*UpdateResult, error) {
	// Get Docker client for the host
	client, ok := u.dockerClients[container.HostName]
	if !ok {
		return nil, fmt.Errorf("no Docker client for host: %s", container.HostName)
	}

	// Pull with auth
	newImageRef := container.Image
	if container.LatestImage != nil && container.LatestImage.Tag != "" {
		newImageRef = container.ImageRef.FullName() + ":" + container.LatestImage.Tag
	}

	if err := client.PullImage(ctx, newImageRef, auth); err != nil {
		return &UpdateResult{
			Container: container.Name,
			Host:      container.HostName,
			OldImage:  container.Image,
			Error:     err.Error(),
		}, err
	}

	// Continue with regular update
	return u.Update(ctx, container)
}
