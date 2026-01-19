// Package notifier provides email notification functionality.
package notifier

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"

	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/config"
)

// EmailChannel sends notifications via email
type EmailChannel struct {
	config config.NotificationConfig
	log    *logrus.Entry
}

// NewEmailChannel creates a new email notification channel
func NewEmailChannel(cfg config.NotificationConfig, log *logrus.Logger) (*EmailChannel, error) {
	if cfg.SMTPServer == "" {
		return nil, fmt.Errorf("SMTP server not configured")
	}
	if len(cfg.Recipients) == 0 {
		return nil, fmt.Errorf("no email recipients configured")
	}

	return &EmailChannel{
		config: cfg,
		log:    log.WithField("channel", "email"),
	}, nil
}

// Name returns the channel name
func (e *EmailChannel) Name() string {
	return "email"
}

// SupportsEvent checks if the channel supports the event type
func (e *EmailChannel) SupportsEvent(eventType EventType) bool {
	// Check severity levels
	if len(e.config.Levels) == 0 {
		return true
	}

	// Map event types to severity levels
	eventLevel := map[EventType]string{
		EventUpdateAvailable:   "minor",
		EventUpdateStarted:     "minor",
		EventUpdateCompleted:   "minor",
		EventUpdateFailed:      "major",
		EventRollbackTriggered: "major",
		EventUpdateQueued:      "patch",
	}

	level, ok := eventLevel[eventType]
	if !ok {
		return true
	}

	for _, l := range e.config.Levels {
		if l == level {
			return true
		}
	}

	return false
}

// Send sends a notification via email
func (e *EmailChannel) Send(ctx context.Context, event *Event) error {
	subject := e.buildSubject(event)
	body, err := e.buildBody(event)
	if err != nil {
		return fmt.Errorf("failed to build email body: %w", err)
	}

	from := e.config.From
	if from == "" {
		from = "dockup@localhost"
	}

	// Build message
	msg := fmt.Sprintf("From: %s\r\n", from)
	msg += fmt.Sprintf("To: %s\r\n", strings.Join(e.config.Recipients, ", "))
	msg += fmt.Sprintf("Subject: %s\r\n", subject)
	msg += "MIME-Version: 1.0\r\n"
	msg += "Content-Type: text/html; charset=\"utf-8\"\r\n"
	msg += "\r\n"
	msg += body

	// Connect to SMTP server
	addr := e.config.SMTPServer
	if e.config.SMTPPort > 0 {
		addr = fmt.Sprintf("%s:%d", e.config.SMTPServer, e.config.SMTPPort)
	} else {
		addr = fmt.Sprintf("%s:25", e.config.SMTPServer)
	}

	err = smtp.SendMail(addr, nil, from, e.config.Recipients, []byte(msg))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	e.log.WithField("recipients", len(e.config.Recipients)).Debug("Email sent successfully")
	return nil
}

// buildSubject builds the email subject
func (e *EmailChannel) buildSubject(event *Event) string {
	prefix := "[Dockup]"

	switch event.Type {
	case EventUpdateAvailable:
		return fmt.Sprintf("%s Update available for %s", prefix, event.Container.Name)
	case EventUpdateStarted:
		return fmt.Sprintf("%s Update started for %s", prefix, event.Container.Name)
	case EventUpdateCompleted:
		return fmt.Sprintf("%s Update completed for %s", prefix, event.Container.Name)
	case EventUpdateFailed:
		return fmt.Sprintf("%s Update FAILED for %s", prefix, event.Container.Name)
	case EventRollbackTriggered:
		return fmt.Sprintf("%s Rollback triggered for %s", prefix, event.Container.Name)
	case EventUpdateQueued:
		return fmt.Sprintf("%s Update queued for %s", prefix, event.Container.Name)
	default:
		return fmt.Sprintf("%s Container event: %s", prefix, event.Container.Name)
	}
}

// buildBody builds the email body
func (e *EmailChannel) buildBody(event *Event) (string, error) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: {{.HeaderColor}}; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background: #f9f9f9; }
        .info-box { background: white; padding: 15px; margin: 10px 0; border-radius: 5px; }
        .label { font-weight: bold; color: #666; }
        .value { color: #333; }
        .footer { text-align: center; padding: 20px; color: #999; font-size: 12px; }
        .error { color: #c62828; background: #ffebee; padding: 10px; border-radius: 5px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h2>{{.Title}}</h2>
        </div>
        <div class="content">
            <div class="info-box">
                <p><span class="label">Container:</span> <span class="value">{{.ContainerName}}</span></p>
                <p><span class="label">Host:</span> <span class="value">{{.Host}}</span></p>
                {{if .Image}}
                <p><span class="label">Image:</span> <span class="value">{{.Image}}</span></p>
                {{end}}
                {{if .NewImage}}
                <p><span class="label">New Image:</span> <span class="value">{{.NewImage}}</span></p>
                {{end}}
                <p><span class="label">Time:</span> <span class="value">{{.Timestamp}}</span></p>
            </div>
            {{if .Error}}
            <div class="error">
                <strong>Error:</strong> {{.Error}}
            </div>
            {{end}}
        </div>
        <div class="footer">
            <p>This email was sent by Dockup - Docker Auto-Update System</p>
        </div>
    </div>
</body>
</html>
`

	data := map[string]string{
		"Title":         string(event.Type),
		"HeaderColor":   e.getHeaderColor(event.Type),
		"ContainerName": event.Container.Name,
		"Host":          event.Container.Host,
		"Timestamp":     event.Timestamp.Format("2006-01-02 15:04:05"),
	}

	if event.Image != nil && event.Image.Current != nil {
		data["Image"] = event.Image.Current.Name
	}
	if event.Image != nil && event.Image.New != nil {
		data["NewImage"] = event.Image.New.Name
	}
	if event.Update != nil && event.Update.Error != "" {
		data["Error"] = event.Update.Error
	}

	t, err := template.New("email").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// getHeaderColor returns the header color based on event type
func (e *EmailChannel) getHeaderColor(eventType EventType) string {
	switch eventType {
	case EventUpdateAvailable:
		return "#2196F3"
	case EventUpdateStarted:
		return "#FF9800"
	case EventUpdateCompleted:
		return "#4CAF50"
	case EventUpdateFailed:
		return "#F44336"
	case EventRollbackTriggered:
		return "#9C27B0"
	case EventUpdateQueued:
		return "#607D8B"
	default:
		return "#333"
	}
}
