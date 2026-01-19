// Package notifier provides notification functionality for update events.
package notifier

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/config"
	"github.com/docker-automation/dockup/internal/database"
	"github.com/docker-automation/dockup/internal/models"
)

// EventType represents the type of notification event
type EventType string

const (
	EventUpdateAvailable   EventType = "update_available"
	EventUpdateStarted     EventType = "update_started"
	EventUpdateCompleted   EventType = "update_completed"
	EventUpdateFailed      EventType = "update_failed"
	EventUpdateQueued      EventType = "update_queued"
	EventRollbackTriggered EventType = "rollback_triggered"
	EventWindowOpened      EventType = "update_window_opened"
)

// Event represents a notification event
type Event struct {
	Type        EventType              `json:"event"`
	Timestamp   time.Time              `json:"timestamp"`
	Container   *ContainerInfo         `json:"container"`
	Image       *ImageInfo             `json:"image,omitempty"`
	Update      *UpdateInfo            `json:"update,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// ContainerInfo contains container information for events
type ContainerInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Host string `json:"host"`
}

// ImageInfo contains image information for events
type ImageInfo struct {
	Current *ImageDetails `json:"current,omitempty"`
	New     *ImageDetails `json:"new,omitempty"`
}

// ImageDetails contains details about an image
type ImageDetails struct {
	Name   string `json:"name"`
	Tag    string `json:"tag"`
	Digest string `json:"digest"`
}

// UpdateInfo contains update operation information
type UpdateInfo struct {
	DurationSeconds int    `json:"duration_seconds,omitempty"`
	Status          string `json:"status"`
	HealthPassed    bool   `json:"health_check_passed,omitempty"`
	Error           string `json:"error,omitempty"`
}

// Channel represents a notification channel interface
type Channel interface {
	// Name returns the channel name
	Name() string

	// Send sends a notification through the channel
	Send(ctx context.Context, event *Event) error

	// SupportsEvent checks if the channel supports the event type
	SupportsEvent(eventType EventType) bool
}

// Manager manages notification channels and dispatches events
type Manager struct {
	channels []Channel
	config   []config.NotificationConfig
	db       database.Database
	log      *logrus.Logger
	mu       sync.RWMutex
}

// NewManager creates a new notification manager
func NewManager(
	notificationConfigs []config.NotificationConfig,
	db database.Database,
	log *logrus.Logger,
) (*Manager, error) {
	m := &Manager{
		config: notificationConfigs,
		db:     db,
		log:    log,
	}

	// Initialize channels
	for _, cfg := range notificationConfigs {
		channel, err := createChannel(cfg, log)
		if err != nil {
			log.Warnf("Failed to create notification channel %s: %v", cfg.Type, err)
			continue
		}
		m.channels = append(m.channels, channel)
		log.Infof("Initialized notification channel: %s", cfg.Type)
	}

	return m, nil
}

// createChannel creates a notification channel from configuration
func createChannel(cfg config.NotificationConfig, log *logrus.Logger) (Channel, error) {
	switch cfg.Type {
	case "webhook":
		return NewWebhookChannel(cfg, log), nil
	case "slack":
		return NewSlackChannel(cfg, log), nil
	case "discord":
		return NewDiscordChannel(cfg, log), nil
	case "email":
		return NewEmailChannel(cfg, log)
	default:
		return nil, fmt.Errorf("unsupported notification type: %s", cfg.Type)
	}
}

// Notify sends a notification event to all configured channels
func (m *Manager) Notify(ctx context.Context, event *Event) error {
	m.mu.RLock()
	channels := m.channels
	m.mu.RUnlock()

	var wg sync.WaitGroup
	var errors []error
	var errorsMu sync.Mutex

	for _, channel := range channels {
		if !channel.SupportsEvent(event.Type) {
			continue
		}

		wg.Add(1)
		go func(ch Channel) {
			defer wg.Done()

			if err := ch.Send(ctx, event); err != nil {
				m.log.WithField("channel", ch.Name()).Errorf("Failed to send notification: %v", err)
				errorsMu.Lock()
				errors = append(errors, err)
				errorsMu.Unlock()
			}
		}(channel)
	}

	wg.Wait()

	if len(errors) > 0 {
		return fmt.Errorf("%d notification(s) failed", len(errors))
	}

	return nil
}

// NotifyUpdateAvailable sends an update available notification
func (m *Manager) NotifyUpdateAvailable(ctx context.Context, container *models.Container) error {
	event := &Event{
		Type:      EventUpdateAvailable,
		Timestamp: time.Now(),
		Container: &ContainerInfo{
			ID:   container.ID,
			Name: container.Name,
			Host: container.HostName,
		},
		Image: &ImageInfo{
			Current: &ImageDetails{
				Name:   container.Image,
				Tag:    container.ImageRef.Tag,
				Digest: container.ImageDigest,
			},
		},
		Metadata: map[string]interface{}{
			"update_mode": container.Config.Mode,
		},
	}

	if container.LatestImage != nil {
		event.Image.New = &ImageDetails{
			Tag:    container.LatestImage.Tag,
			Digest: container.LatestImage.Digest,
		}
	}

	return m.Notify(ctx, event)
}

// NotifyUpdateStarted sends an update started notification
func (m *Manager) NotifyUpdateStarted(ctx context.Context, container *models.Container) error {
	return m.Notify(ctx, &Event{
		Type:      EventUpdateStarted,
		Timestamp: time.Now(),
		Container: &ContainerInfo{
			ID:   container.ID,
			Name: container.Name,
			Host: container.HostName,
		},
		Image: &ImageInfo{
			Current: &ImageDetails{
				Name:   container.Image,
				Digest: container.ImageDigest,
			},
		},
		Update: &UpdateInfo{
			Status: "started",
		},
	})
}

// NotifyUpdateCompleted sends an update completed notification
func (m *Manager) NotifyUpdateCompleted(
	ctx context.Context,
	container *models.Container,
	newImage string,
	duration time.Duration,
	healthPassed bool,
) error {
	return m.Notify(ctx, &Event{
		Type:      EventUpdateCompleted,
		Timestamp: time.Now(),
		Container: &ContainerInfo{
			ID:   container.ID,
			Name: container.Name,
			Host: container.HostName,
		},
		Image: &ImageInfo{
			Current: &ImageDetails{
				Name:   container.Image,
				Digest: container.ImageDigest,
			},
			New: &ImageDetails{
				Name: newImage,
			},
		},
		Update: &UpdateInfo{
			DurationSeconds: int(duration.Seconds()),
			Status:          "success",
			HealthPassed:    healthPassed,
		},
	})
}

// NotifyUpdateFailed sends an update failed notification
func (m *Manager) NotifyUpdateFailed(
	ctx context.Context,
	container *models.Container,
	err error,
) error {
	return m.Notify(ctx, &Event{
		Type:      EventUpdateFailed,
		Timestamp: time.Now(),
		Container: &ContainerInfo{
			ID:   container.ID,
			Name: container.Name,
			Host: container.HostName,
		},
		Image: &ImageInfo{
			Current: &ImageDetails{
				Name:   container.Image,
				Digest: container.ImageDigest,
			},
		},
		Update: &UpdateInfo{
			Status: "failed",
			Error:  err.Error(),
		},
	})
}

// NotifyUpdateQueued sends an update queued notification
func (m *Manager) NotifyUpdateQueued(
	ctx context.Context,
	container *models.Container,
	nextWindow *time.Time,
) error {
	metadata := map[string]interface{}{
		"reason": "outside_update_window",
	}
	if nextWindow != nil {
		metadata["next_window"] = nextWindow.Format(time.RFC3339)
	}

	return m.Notify(ctx, &Event{
		Type:      EventUpdateQueued,
		Timestamp: time.Now(),
		Container: &ContainerInfo{
			ID:   container.ID,
			Name: container.Name,
			Host: container.HostName,
		},
		Metadata: metadata,
	})
}

// NotifyRollback sends a rollback notification
func (m *Manager) NotifyRollback(
	ctx context.Context,
	container *models.Container,
	reason string,
) error {
	return m.Notify(ctx, &Event{
		Type:      EventRollbackTriggered,
		Timestamp: time.Now(),
		Container: &ContainerInfo{
			ID:   container.ID,
			Name: container.Name,
			Host: container.HostName,
		},
		Image: &ImageInfo{
			Current: &ImageDetails{
				Name:   container.Image,
				Digest: container.ImageDigest,
			},
		},
		Update: &UpdateInfo{
			Status: "rolled_back",
			Error:  reason,
		},
	})
}

// AddChannel adds a notification channel at runtime
func (m *Manager) AddChannel(channel Channel) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.channels = append(m.channels, channel)
}

// GetChannels returns all registered channels
func (m *Manager) GetChannels() []Channel {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.channels
}
