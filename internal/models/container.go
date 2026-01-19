// Package models contains data models used throughout the application.
package models

import (
	"time"

	"github.com/docker-automation/dockup/internal/config"
)

// Container represents a Docker container with its update configuration
type Container struct {
	// Container identification
	ID       string `json:"id"`
	Name     string `json:"name"`
	HostName string `json:"host_name"`

	// Image information
	Image       string `json:"image"`
	ImageID     string `json:"image_id"`
	ImageDigest string `json:"image_digest"`

	// Container state
	Status  string    `json:"status"`
	State   string    `json:"state"`
	Created time.Time `json:"created"`

	// Configuration from labels
	Labels     map[string]string       `json:"labels"`
	Config     *config.ContainerLabels `json:"config"`
	RawLabels  map[string]string       `json:"raw_labels"`

	// Parsed image reference
	ImageRef *ImageReference `json:"image_ref"`

	// Update status
	UpdateAvailable bool           `json:"update_available"`
	LatestImage     *ImageManifest `json:"latest_image,omitempty"`
	LastChecked     time.Time      `json:"last_checked"`
	LastUpdated     time.Time      `json:"last_updated,omitempty"`

	// Container configuration (for recreation)
	Ports    []PortBinding `json:"ports"`
	Mounts   []MountInfo   `json:"mounts"`
	Networks []string      `json:"networks"`
	Env      []string      `json:"env"`
}

// PortBinding represents a container port binding
type PortBinding struct {
	ContainerPort int    `json:"container_port"`
	HostPort      int    `json:"host_port"`
	HostIP        string `json:"host_ip"`
	Protocol      string `json:"protocol"`
}

// MountInfo represents a container mount/volume
type MountInfo struct {
	Type        string `json:"type"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Mode        string `json:"mode"`
	RW          bool   `json:"rw"`
}

// ContainerFilter represents filter criteria for listing containers
type ContainerFilter struct {
	Host         string   `json:"host,omitempty"`
	Name         string   `json:"name,omitempty"`
	Image        string   `json:"image,omitempty"`
	Status       string   `json:"status,omitempty"`
	Labels       []string `json:"labels,omitempty"`
	UpdateMode   string   `json:"update_mode,omitempty"`
	HasUpdates   *bool    `json:"has_updates,omitempty"`
	EnabledOnly  bool     `json:"enabled_only,omitempty"`
}

// ContainerStats represents container statistics
type ContainerStats struct {
	TotalContainers   int `json:"total_containers"`
	EnabledContainers int `json:"enabled_containers"`
	UpdatesAvailable  int `json:"updates_available"`
	UpdatesPending    int `json:"updates_pending"`
	AutoUpdateEnabled int `json:"auto_update_enabled"`
	NotifyOnly        int `json:"notify_only"`
	ManualOnly        int `json:"manual_only"`
}

// ContainerEvent represents a container-related event
type ContainerEvent struct {
	ID          string                 `json:"id"`
	Timestamp   time.Time              `json:"timestamp"`
	Type        ContainerEventType     `json:"type"`
	ContainerID string                 `json:"container_id"`
	Container   string                 `json:"container"`
	Host        string                 `json:"host"`
	Image       string                 `json:"image"`
	Details     map[string]interface{} `json:"details,omitempty"`
}

// ContainerEventType represents the type of container event
type ContainerEventType string

const (
	EventContainerStarted  ContainerEventType = "container_started"
	EventContainerStopped  ContainerEventType = "container_stopped"
	EventContainerCreated  ContainerEventType = "container_created"
	EventContainerRemoved  ContainerEventType = "container_removed"
	EventUpdateAvailable   ContainerEventType = "update_available"
	EventUpdateStarted     ContainerEventType = "update_started"
	EventUpdateCompleted   ContainerEventType = "update_completed"
	EventUpdateFailed      ContainerEventType = "update_failed"
	EventUpdateQueued      ContainerEventType = "update_queued"
	EventRollbackTriggered ContainerEventType = "rollback_triggered"
	EventRollbackCompleted ContainerEventType = "rollback_completed"
	EventRollbackFailed    ContainerEventType = "rollback_failed"
	EventHealthCheckPassed ContainerEventType = "health_check_passed"
	EventHealthCheckFailed ContainerEventType = "health_check_failed"
)

// IsUpdateEnabled returns true if auto-update is enabled for this container
func (c *Container) IsUpdateEnabled() bool {
	return c.Config != nil && c.Config.Enable
}

// IsAutoUpdate returns true if the container is configured for automatic updates
func (c *Container) IsAutoUpdate() bool {
	return c.Config != nil && c.Config.Enable && c.Config.Mode == "auto"
}

// IsNotifyOnly returns true if the container is configured for notification only
func (c *Container) IsNotifyOnly() bool {
	return c.Config != nil && c.Config.Enable && c.Config.Mode == "notify"
}

// IsManual returns true if the container is configured for manual updates only
func (c *Container) IsManual() bool {
	return c.Config != nil && c.Config.Enable && c.Config.Mode == "manual"
}

// ShouldUpdate returns true if the container should be updated now
func (c *Container) ShouldUpdate(now time.Time) bool {
	if !c.IsAutoUpdate() {
		return false
	}
	if !c.UpdateAvailable {
		return false
	}
	if c.Config != nil && !c.Config.IsInWindow(now) {
		return false
	}
	return true
}

// UniqueID returns a unique identifier for the container across hosts
func (c *Container) UniqueID() string {
	return c.HostName + "/" + c.ID
}
