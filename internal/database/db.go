// Package database provides database interfaces and implementations.
package database

import (
	"context"
	"time"

	"github.com/docker-automation/dockup/internal/models"
)

// Database interface defines methods for data persistence
type Database interface {
	// Initialize sets up the database
	Initialize(ctx context.Context) error

	// Close closes the database connection
	Close() error

	// Update history operations
	SaveUpdateHistory(ctx context.Context, history *UpdateHistory) error
	GetUpdateHistory(ctx context.Context, filter *HistoryFilter) ([]*UpdateHistory, error)
	GetUpdateHistoryByContainer(ctx context.Context, containerID string, limit int) ([]*UpdateHistory, error)

	// Webhook log operations
	SaveWebhookLog(ctx context.Context, log *WebhookLog) error
	GetWebhookLogs(ctx context.Context, filter *WebhookLogFilter) ([]*WebhookLog, error)

	// Container state operations
	SaveContainerState(ctx context.Context, state *ContainerState) error
	GetContainerState(ctx context.Context, containerID string) (*ContainerState, error)
	ListContainerStates(ctx context.Context) ([]*ContainerState, error)

	// Queue operations
	SaveQueueItem(ctx context.Context, item *QueueItemRecord) error
	GetQueueItems(ctx context.Context) ([]*QueueItemRecord, error)
	DeleteQueueItem(ctx context.Context, id string) error

	// Managed Stack operations
	SaveStack(ctx context.Context, stack *ManagedStack) error
	GetStack(ctx context.Context, id string) (*ManagedStack, error)
	GetStackByName(ctx context.Context, name string) (*ManagedStack, error)
	ListStacks(ctx context.Context) ([]*ManagedStack, error)
	UpdateStack(ctx context.Context, stack *ManagedStack) error
	DeleteStack(ctx context.Context, id string) error
}

// UpdateHistory represents a record of a container update
type UpdateHistory struct {
	ID            string        `json:"id"`
	ContainerID   string        `json:"container_id"`
	ContainerName string        `json:"container_name"`
	HostName      string        `json:"host_name"`
	OldImage      string        `json:"old_image"`
	NewImage      string        `json:"new_image"`
	OldDigest     string        `json:"old_digest"`
	NewDigest     string        `json:"new_digest"`
	Status        string        `json:"status"` // success, failed, rolled_back
	VersionType   string        `json:"version_type"` // major, minor, patch
	Duration      time.Duration `json:"duration"`
	Error         string        `json:"error,omitempty"`
	RolledBack    bool          `json:"rolled_back"`
	HealthPassed  bool          `json:"health_passed"`
	StartedAt     time.Time     `json:"started_at"`
	CompletedAt   time.Time     `json:"completed_at"`
	CreatedAt     time.Time     `json:"created_at"`
}

// HistoryFilter represents filter criteria for update history
type HistoryFilter struct {
	ContainerID   string     `json:"container_id,omitempty"`
	ContainerName string     `json:"container_name,omitempty"`
	HostName      string     `json:"host_name,omitempty"`
	Status        string     `json:"status,omitempty"`
	StartDate     *time.Time `json:"start_date,omitempty"`
	EndDate       *time.Time `json:"end_date,omitempty"`
	Limit         int        `json:"limit,omitempty"`
	Offset        int        `json:"offset,omitempty"`
}

// WebhookLog represents a webhook delivery log entry
type WebhookLog struct {
	ID           string        `json:"id"`
	WebhookURL   string        `json:"webhook_url"`
	Event        string        `json:"event"`
	Payload      string        `json:"payload"`
	StatusCode   int           `json:"status_code"`
	Response     string        `json:"response,omitempty"`
	Duration     time.Duration `json:"duration"`
	Success      bool          `json:"success"`
	Error        string        `json:"error,omitempty"`
	Attempts     int           `json:"attempts"`
	ContainerID  string        `json:"container_id,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
}

// WebhookLogFilter represents filter criteria for webhook logs
type WebhookLogFilter struct {
	WebhookURL  string     `json:"webhook_url,omitempty"`
	Event       string     `json:"event,omitempty"`
	Success     *bool      `json:"success,omitempty"`
	ContainerID string     `json:"container_id,omitempty"`
	StartDate   *time.Time `json:"start_date,omitempty"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	Limit       int        `json:"limit,omitempty"`
	Offset      int        `json:"offset,omitempty"`
}

// ContainerState represents the stored state of a container
type ContainerState struct {
	ContainerID     string                       `json:"container_id"`
	ContainerName   string                       `json:"container_name"`
	HostName        string                       `json:"host_name"`
	Image           string                       `json:"image"`
	ImageDigest     string                       `json:"image_digest"`
	LatestDigest    string                       `json:"latest_digest,omitempty"`
	UpdateAvailable bool                         `json:"update_available"`
	LastChecked     time.Time                    `json:"last_checked"`
	LastUpdated     time.Time                    `json:"last_updated,omitempty"`
	Config          *models.ImageManifest        `json:"config,omitempty"`
	UpdatedAt       time.Time                    `json:"updated_at"`
}

// QueueItemRecord represents a queued update record
type QueueItemRecord struct {
	ID            string     `json:"id"`
	ContainerID   string     `json:"container_id"`
	ContainerName string     `json:"container_name"`
	HostName      string     `json:"host_name"`
	Image         string     `json:"image"`
	NewDigest     string     `json:"new_digest"`
	Reason        string     `json:"reason"`
	NextWindow    *time.Time `json:"next_window,omitempty"`
	Attempts      int        `json:"attempts"`
	LastAttempt   *time.Time `json:"last_attempt,omitempty"`
	QueuedAt      time.Time  `json:"queued_at"`
}

// Stats represents database statistics
type Stats struct {
	TotalUpdates      int `json:"total_updates"`
	SuccessfulUpdates int `json:"successful_updates"`
	FailedUpdates     int `json:"failed_updates"`
	RolledBackUpdates int `json:"rolled_back_updates"`
	WebhooksTotal     int `json:"webhooks_total"`
	WebhooksSuccess   int `json:"webhooks_success"`
	WebhooksFailed    int `json:"webhooks_failed"`
	QueuedItems       int `json:"queued_items"`
}

// ManagedStack represents a stack that is managed by Dockup
type ManagedStack struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Description  string            `json:"description,omitempty"`
	ComposeFile  string            `json:"compose_file"`           // The docker-compose.yml content
	EnvVars      map[string]string `json:"env_vars,omitempty"`     // Environment variables
	ProjectDir   string            `json:"project_dir,omitempty"`  // Working directory for the stack
	Status       string            `json:"status"`                 // deployed, stopped, error, pending
	Version      int               `json:"version"`                // Version number for tracking changes
	LastDeployed *time.Time        `json:"last_deployed,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// StackEnvVar represents an environment variable for a stack
type StackEnvVar struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	IsSecret bool   `json:"is_secret,omitempty"`
}
