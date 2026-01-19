// Package updater provides rollback functionality for failed updates.
package updater

import (
	"context"
	"fmt"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/docker"
	"github.com/docker-automation/dockup/internal/models"
)

// RollbackManager handles rollback operations
type RollbackManager struct {
	log *logrus.Logger
}

// NewRollbackManager creates a new rollback manager
func NewRollbackManager(log *logrus.Logger) *RollbackManager {
	return &RollbackManager{log: log}
}

// RollbackInfo contains information needed to rollback an update
type RollbackInfo struct {
	ContainerID   string            `json:"container_id"`
	ContainerName string            `json:"container_name"`
	HostName      string            `json:"host_name"`
	ImageID       string            `json:"image_id"`
	Image         string            `json:"image"`
	CreatedAt     time.Time         `json:"created_at"`
	Config        *ContainerConfig  `json:"config"`
}

// ContainerConfig stores container configuration for rollback
type ContainerConfig struct {
	Image        string              `json:"image"`
	Env          []string            `json:"env"`
	Labels       map[string]string   `json:"labels"`
	Cmd          []string            `json:"cmd,omitempty"`
	Entrypoint   []string            `json:"entrypoint,omitempty"`
	WorkingDir   string              `json:"working_dir,omitempty"`
	User         string              `json:"user,omitempty"`
	ExposedPorts map[string]struct{} `json:"exposed_ports,omitempty"`
	Volumes      map[string]struct{} `json:"volumes,omitempty"`
	
	// Host config
	Binds         []string          `json:"binds,omitempty"`
	PortBindings  map[string][]PortBinding `json:"port_bindings,omitempty"`
	NetworkMode   string            `json:"network_mode,omitempty"`
	RestartPolicy string            `json:"restart_policy,omitempty"`
	Privileged    bool              `json:"privileged,omitempty"`
	
	// Networks
	Networks      []string          `json:"networks,omitempty"`
}

// PortBinding represents a port binding
type PortBinding struct {
	HostIP   string `json:"host_ip"`
	HostPort string `json:"host_port"`
}

// SaveRollbackInfo captures the current container state for potential rollback
func (rm *RollbackManager) SaveRollbackInfo(
	ctx context.Context,
	client *docker.Client,
	container *models.Container,
) (*RollbackInfo, error) {
	log := rm.log.WithFields(logrus.Fields{
		"container": container.Name,
		"host":      container.HostName,
	})

	log.Debug("Saving rollback info")

	info := &RollbackInfo{
		ContainerID:   container.ID,
		ContainerName: container.Name,
		HostName:      container.HostName,
		ImageID:       container.ImageID,
		Image:         container.Image,
		CreatedAt:     time.Now(),
		Config: &ContainerConfig{
			Image:    container.Image,
			Env:      container.Env,
			Labels:   container.Labels,
			Networks: container.Networks,
		},
	}

	// Save port bindings
	if len(container.Ports) > 0 {
		info.Config.PortBindings = make(map[string][]PortBinding)
		for _, p := range container.Ports {
			key := fmt.Sprintf("%d/%s", p.ContainerPort, p.Protocol)
			info.Config.PortBindings[key] = append(info.Config.PortBindings[key], PortBinding{
				HostIP:   p.HostIP,
				HostPort: fmt.Sprintf("%d", p.HostPort),
			})
		}
	}

	// Save mounts as binds
	for _, m := range container.Mounts {
		if m.Type == "bind" || m.Type == "volume" {
			bind := m.Source + ":" + m.Destination
			if !m.RW {
				bind += ":ro"
			}
			info.Config.Binds = append(info.Config.Binds, bind)
		}
	}

	// Save host config info
	if container.HostConfig != nil {
		info.Config.NetworkMode = container.HostConfig.NetworkMode
		info.Config.RestartPolicy = container.HostConfig.RestartPolicy
		info.Config.Privileged = container.HostConfig.Privileged
	}

	log.Debug("Rollback info saved successfully")
	return info, nil
}

// Rollback performs a rollback to the previous container state
func (rm *RollbackManager) Rollback(
	ctx context.Context,
	client *docker.Client,
	info *RollbackInfo,
) error {
	log := rm.log.WithFields(logrus.Fields{
		"container": info.ContainerName,
		"host":      info.HostName,
		"image":     info.Image,
	})

	log.Info("Starting rollback")

	// Build container config from saved info
	cfg := rm.buildContainerConfig(info)
	hostCfg := rm.buildHostConfig(info)

	// Create the container with the old configuration
	newID, err := client.CreateContainer(ctx, info.ContainerName, cfg, hostCfg)
	if err != nil {
		log.Errorf("Failed to create rollback container: %v", err)
		return fmt.Errorf("failed to create rollback container: %w", err)
	}

	// Start the container
	if err := client.StartContainer(ctx, newID); err != nil {
		log.Errorf("Failed to start rollback container: %v", err)
		// Try to cleanup
		client.RemoveContainer(ctx, newID)
		return fmt.Errorf("failed to start rollback container: %w", err)
	}

	// Connect to networks
	for _, network := range info.Config.Networks {
		// TODO: Connect container to network
		_ = network
	}

	log.Info("Rollback completed successfully")
	return nil
}

// buildContainerConfig builds container.Config from RollbackInfo
func (rm *RollbackManager) buildContainerConfig(info *RollbackInfo) *container.Config {
	cfg := &container.Config{
		Image:  info.Image,
		Env:    info.Config.Env,
		Labels: info.Config.Labels,
	}

	if len(info.Config.Cmd) > 0 {
		cfg.Cmd = info.Config.Cmd
	}

	if len(info.Config.Entrypoint) > 0 {
		cfg.Entrypoint = info.Config.Entrypoint
	}

	if info.Config.WorkingDir != "" {
		cfg.WorkingDir = info.Config.WorkingDir
	}

	if info.Config.User != "" {
		cfg.User = info.Config.User
	}

	return cfg
}

// buildHostConfig builds container.HostConfig from RollbackInfo
func (rm *RollbackManager) buildHostConfig(info *RollbackInfo) *container.HostConfig {
	hostCfg := &container.HostConfig{
		Binds:      info.Config.Binds,
		Privileged: info.Config.Privileged,
	}

	if info.Config.NetworkMode != "" {
		hostCfg.NetworkMode = container.NetworkMode(info.Config.NetworkMode)
	}

	// Set restart policy
	switch info.Config.RestartPolicy {
	case "always":
		hostCfg.RestartPolicy = container.RestartPolicy{Name: "always"}
	case "unless-stopped":
		hostCfg.RestartPolicy = container.RestartPolicy{Name: "unless-stopped"}
	case "on-failure":
		hostCfg.RestartPolicy = container.RestartPolicy{Name: "on-failure"}
	}

	return hostCfg
}

// RollbackResult represents the result of a rollback operation
type RollbackResult struct {
	Success       bool          `json:"success"`
	ContainerID   string        `json:"container_id"`
	ContainerName string        `json:"container_name"`
	Image         string        `json:"image"`
	Duration      time.Duration `json:"duration"`
	Error         string        `json:"error,omitempty"`
}

// RollbackWithResult performs rollback and returns detailed result
func (rm *RollbackManager) RollbackWithResult(
	ctx context.Context,
	client *docker.Client,
	info *RollbackInfo,
) *RollbackResult {
	startTime := time.Now()

	result := &RollbackResult{
		ContainerID:   info.ContainerID,
		ContainerName: info.ContainerName,
		Image:         info.Image,
	}

	err := rm.Rollback(ctx, client, info)
	result.Duration = time.Since(startTime)

	if err != nil {
		result.Error = err.Error()
	} else {
		result.Success = true
	}

	return result
}

// CanRollback checks if rollback is possible
func (rm *RollbackManager) CanRollback(ctx context.Context, client *docker.Client, info *RollbackInfo) (bool, string) {
	// Check if the old image still exists
	_, err := client.GetImage(ctx, info.ImageID)
	if err != nil {
		return false, "Old image no longer available"
	}

	return true, ""
}
