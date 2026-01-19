// Package notifier provides webhook notification functionality.
package notifier

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/config"
)

// WebhookChannel sends notifications via HTTP webhooks
type WebhookChannel struct {
	config     config.NotificationConfig
	httpClient *http.Client
	log        *logrus.Entry
}

// NewWebhookChannel creates a new webhook notification channel
func NewWebhookChannel(cfg config.NotificationConfig, log *logrus.Logger) *WebhookChannel {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	return &WebhookChannel{
		config: cfg,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		log: log.WithField("channel", "webhook"),
	}
}

// Name returns the channel name
func (w *WebhookChannel) Name() string {
	return "webhook"
}

// SupportsEvent checks if the channel supports the event type
func (w *WebhookChannel) SupportsEvent(eventType EventType) bool {
	// Check if event is in the configured events list
	if len(w.config.Events) == 0 {
		return true // All events if not specified
	}

	for _, e := range w.config.Events {
		if e == string(eventType) {
			return true
		}
	}

	return false
}

// Send sends a notification via webhook
func (w *WebhookChannel) Send(ctx context.Context, event *Event) error {
	url := w.config.URL
	if url == "" {
		url = w.config.WebhookURL
	}

	if url == "" {
		return fmt.Errorf("webhook URL not configured")
	}

	// Marshal payload
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Dockup/1.0")
	req.Header.Set("X-Dockup-Event", string(event.Type))
	req.Header.Set("X-Dockup-Delivery", uuid.New().String())

	// Add custom headers
	for key, value := range w.config.Headers {
		req.Header.Set(key, value)
	}

	// Add signature if configured
	if w.config.Signature.Enabled && w.config.Signature.Secret != "" {
		signature := w.signPayload(payload)
		req.Header.Set("X-Dockup-Signature", signature)
		req.Header.Set("X-Signature-256", "sha256="+signature)
	}

	// Send with retry
	var lastErr error
	maxAttempts := 1
	if w.config.Retry.MaxAttempts > 0 {
		maxAttempts = w.config.Retry.MaxAttempts
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if attempt > 1 {
			delay := w.calculateBackoff(attempt)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}

		resp, err := w.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed: %w", err)
			w.log.WithField("attempt", attempt).Warnf("Webhook request failed: %v", err)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			w.log.WithFields(logrus.Fields{
				"event":  event.Type,
				"status": resp.StatusCode,
			}).Debug("Webhook sent successfully")
			return nil
		}

		lastErr = fmt.Errorf("webhook returned status %d: %s", resp.StatusCode, string(body))
		w.log.WithFields(logrus.Fields{
			"attempt": attempt,
			"status":  resp.StatusCode,
		}).Warnf("Webhook failed: %s", string(body))
	}

	return lastErr
}

// signPayload creates an HMAC signature for the payload
func (w *WebhookChannel) signPayload(payload []byte) string {
	mac := hmac.New(sha256.New, []byte(w.config.Signature.Secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// calculateBackoff calculates the delay for retry backoff
func (w *WebhookChannel) calculateBackoff(attempt int) time.Duration {
	initialDelay := w.config.Retry.InitialDelay
	if initialDelay == 0 {
		initialDelay = time.Second
	}

	switch w.config.Retry.Backoff {
	case "exponential":
		return initialDelay * time.Duration(1<<uint(attempt-1))
	case "linear":
		return initialDelay * time.Duration(attempt)
	default:
		return initialDelay
	}
}

// SlackChannel sends notifications to Slack
type SlackChannel struct {
	config     config.NotificationConfig
	httpClient *http.Client
	log        *logrus.Entry
}

// NewSlackChannel creates a new Slack notification channel
func NewSlackChannel(cfg config.NotificationConfig, log *logrus.Logger) *SlackChannel {
	return &SlackChannel{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		log: log.WithField("channel", "slack"),
	}
}

// Name returns the channel name
func (s *SlackChannel) Name() string {
	return "slack"
}

// SupportsEvent checks if the channel supports the event type
func (s *SlackChannel) SupportsEvent(eventType EventType) bool {
	return true // Slack supports all events
}

// Send sends a notification to Slack
func (s *SlackChannel) Send(ctx context.Context, event *Event) error {
	url := s.config.WebhookURL
	if url == "" {
		return fmt.Errorf("slack webhook URL not configured")
	}

	// Build Slack message
	message := s.buildSlackMessage(event)

	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal slack message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("slack request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("slack returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// buildSlackMessage builds a Slack message from an event
func (s *SlackChannel) buildSlackMessage(event *Event) map[string]interface{} {
	color := "#36a64f" // Green for success
	title := "Container Update"

	switch event.Type {
	case EventUpdateAvailable:
		color = "#2196F3"
		title = "Update Available"
	case EventUpdateStarted:
		color = "#FF9800"
		title = "Update Started"
	case EventUpdateCompleted:
		color = "#4CAF50"
		title = "Update Completed"
	case EventUpdateFailed:
		color = "#F44336"
		title = "Update Failed"
	case EventRollbackTriggered:
		color = "#9C27B0"
		title = "Rollback Triggered"
	case EventUpdateQueued:
		color = "#607D8B"
		title = "Update Queued"
	}

	text := fmt.Sprintf("*%s*: %s on %s",
		title,
		event.Container.Name,
		event.Container.Host,
	)

	if event.Image != nil && event.Image.Current != nil {
		text += fmt.Sprintf("\nImage: `%s`", event.Image.Current.Name)
	}

	if event.Update != nil && event.Update.Error != "" {
		text += fmt.Sprintf("\nError: %s", event.Update.Error)
	}

	return map[string]interface{}{
		"attachments": []map[string]interface{}{
			{
				"color":      color,
				"text":       text,
				"footer":     "Dockup",
				"footer_icon": "https://www.docker.com/favicon.ico",
				"ts":         event.Timestamp.Unix(),
			},
		},
	}
}

// DiscordChannel sends notifications to Discord
type DiscordChannel struct {
	config     config.NotificationConfig
	httpClient *http.Client
	log        *logrus.Entry
}

// NewDiscordChannel creates a new Discord notification channel
func NewDiscordChannel(cfg config.NotificationConfig, log *logrus.Logger) *DiscordChannel {
	return &DiscordChannel{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		log: log.WithField("channel", "discord"),
	}
}

// Name returns the channel name
func (d *DiscordChannel) Name() string {
	return "discord"
}

// SupportsEvent checks if the channel supports the event type
func (d *DiscordChannel) SupportsEvent(eventType EventType) bool {
	return true
}

// Send sends a notification to Discord
func (d *DiscordChannel) Send(ctx context.Context, event *Event) error {
	url := d.config.WebhookURL
	if url == "" {
		url = d.config.URL
	}
	if url == "" {
		return fmt.Errorf("discord webhook URL not configured")
	}

	// Build Discord message
	message := d.buildDiscordMessage(event)

	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal discord message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("discord request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("discord returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// buildDiscordMessage builds a Discord message from an event
func (d *DiscordChannel) buildDiscordMessage(event *Event) map[string]interface{} {
	color := 0x36a64f // Green

	switch event.Type {
	case EventUpdateAvailable:
		color = 0x2196F3
	case EventUpdateStarted:
		color = 0xFF9800
	case EventUpdateCompleted:
		color = 0x4CAF50
	case EventUpdateFailed:
		color = 0xF44336
	case EventRollbackTriggered:
		color = 0x9C27B0
	}

	fields := []map[string]interface{}{
		{
			"name":   "Container",
			"value":  event.Container.Name,
			"inline": true,
		},
		{
			"name":   "Host",
			"value":  event.Container.Host,
			"inline": true,
		},
	}

	if event.Image != nil && event.Image.Current != nil {
		fields = append(fields, map[string]interface{}{
			"name":   "Image",
			"value":  event.Image.Current.Name,
			"inline": false,
		})
	}

	return map[string]interface{}{
		"embeds": []map[string]interface{}{
			{
				"title":       string(event.Type),
				"color":       color,
				"fields":      fields,
				"timestamp":   event.Timestamp.Format(time.RFC3339),
				"footer": map[string]interface{}{
					"text": "Dockup",
				},
			},
		},
	}
}
