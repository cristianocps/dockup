// Package config provides label parsing and validation for container labels.
package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// LabelPrefix is the default prefix for all labels
const DefaultLabelPrefix = "docker.auto-update"

// Label keys (without prefix)
const (
	LabelEnable            = "enable"
	LabelMode              = "mode"
	LabelVersionConstraint = "version-constraint"
	LabelRegistry          = "registry"

	// Update windows
	LabelWindowDays     = "window.days"
	LabelWindowStart    = "window.start"
	LabelWindowEnd      = "window.end"
	LabelWindowTimezone = "window.timezone"

	// Health checks
	LabelHealthcheckType     = "healthcheck.type"
	LabelHealthcheckEndpoint = "healthcheck.endpoint"
	LabelHealthcheckTimeout  = "healthcheck.timeout"
	LabelHealthcheckInterval = "healthcheck.interval"
	LabelHealthcheckRetries  = "healthcheck.retries"

	// Hooks
	LabelHookPreUpdate  = "hook.pre-update"
	LabelHookPostUpdate = "hook.post-update"
	LabelHookPreStop    = "hook.pre-stop"

	// Notifications
	LabelNotifyLevels  = "notify.levels"
	LabelNotifyWebhook = "notify.webhook"

	// Rollback
	LabelRollbackEnable          = "rollback.enable"
	LabelRollbackOnHealthFailure = "rollback.on-health-failure"
)

// ContainerLabels represents parsed container labels for auto-update configuration
type ContainerLabels struct {
	// Core settings
	Enable            bool   `json:"enable"`
	Mode              string `json:"mode"` // "auto", "notify", "manual"
	VersionConstraint string `json:"version_constraint"`
	Registry          string `json:"registry"`

	// Update windows
	Windows []UpdateWindow `json:"windows"`

	// Health check configuration
	HealthCheck HealthCheckConfig `json:"health_check"`

	// Lifecycle hooks
	Hooks HooksConfig `json:"hooks"`

	// Notification settings
	Notify NotifyConfig `json:"notify"`

	// Rollback settings
	Rollback RollbackConfig `json:"rollback"`
}

// UpdateWindow represents a time window for updates
type UpdateWindow struct {
	Days     []string `json:"days"` // e.g., ["monday", "tuesday"] or ["*"] for all
	Start    string   `json:"start"` // e.g., "02:00"
	End      string   `json:"end"`   // e.g., "04:00"
	Timezone string   `json:"timezone"`
}

// HealthCheckConfig represents health check configuration
type HealthCheckConfig struct {
	Type     string        `json:"type"` // "http", "tcp", "command", "none"
	Endpoint string        `json:"endpoint"`
	Timeout  time.Duration `json:"timeout"`
	Interval time.Duration `json:"interval"`
	Retries  int           `json:"retries"`
}

// HooksConfig represents lifecycle hooks
type HooksConfig struct {
	PreUpdate  string `json:"pre_update"`
	PostUpdate string `json:"post_update"`
	PreStop    string `json:"pre_stop"`
}

// NotifyConfig represents notification settings
type NotifyConfig struct {
	Levels  []string `json:"levels"` // "major", "minor", "patch"
	Webhook string   `json:"webhook"`
}

// RollbackConfig represents rollback settings
type RollbackConfig struct {
	Enable          bool `json:"enable"`
	OnHealthFailure bool `json:"on_health_failure"`
}

// LabelParser parses container labels into ContainerLabels
type LabelParser struct {
	prefix string
}

// NewLabelParser creates a new LabelParser with the given prefix
func NewLabelParser(prefix string) *LabelParser {
	if prefix == "" {
		prefix = DefaultLabelPrefix
	}
	return &LabelParser{prefix: prefix}
}

// Parse parses Docker container labels into ContainerLabels
func (p *LabelParser) Parse(labels map[string]string) (*ContainerLabels, error) {
	cl := &ContainerLabels{
		Enable:            false,
		Mode:              "notify",
		VersionConstraint: "latest",
		HealthCheck: HealthCheckConfig{
			Type:     "none",
			Timeout:  30 * time.Second,
			Interval: 10 * time.Second,
			Retries:  3,
		},
		Rollback: RollbackConfig{
			Enable:          true,
			OnHealthFailure: true,
		},
	}

	// Check if any auto-update labels are present
	hasLabels := false
	for key := range labels {
		if strings.HasPrefix(key, p.prefix+".") {
			hasLabels = true
			break
		}
	}

	if !hasLabels {
		return cl, nil
	}

	// Parse core labels
	if v, ok := p.getLabel(labels, LabelEnable); ok {
		cl.Enable = p.parseBool(v)
	} else {
		// Enable by default if any auto-update labels are present
		cl.Enable = true
	}

	if v, ok := p.getLabel(labels, LabelMode); ok {
		cl.Mode = v
	}

	if v, ok := p.getLabel(labels, LabelVersionConstraint); ok {
		cl.VersionConstraint = v
	}

	if v, ok := p.getLabel(labels, LabelRegistry); ok {
		cl.Registry = v
	}

	// Parse update windows
	windows, err := p.parseWindows(labels)
	if err != nil {
		return nil, fmt.Errorf("failed to parse windows: %w", err)
	}
	cl.Windows = windows

	// Parse health check
	if v, ok := p.getLabel(labels, LabelHealthcheckType); ok {
		cl.HealthCheck.Type = v
	}
	if v, ok := p.getLabel(labels, LabelHealthcheckEndpoint); ok {
		cl.HealthCheck.Endpoint = v
	}
	if v, ok := p.getLabel(labels, LabelHealthcheckTimeout); ok {
		d, err := time.ParseDuration(v)
		if err == nil {
			cl.HealthCheck.Timeout = d
		}
	}
	if v, ok := p.getLabel(labels, LabelHealthcheckInterval); ok {
		d, err := time.ParseDuration(v)
		if err == nil {
			cl.HealthCheck.Interval = d
		}
	}
	if v, ok := p.getLabel(labels, LabelHealthcheckRetries); ok {
		if n, err := strconv.Atoi(v); err == nil {
			cl.HealthCheck.Retries = n
		}
	}

	// Parse hooks
	if v, ok := p.getLabel(labels, LabelHookPreUpdate); ok {
		cl.Hooks.PreUpdate = v
	}
	if v, ok := p.getLabel(labels, LabelHookPostUpdate); ok {
		cl.Hooks.PostUpdate = v
	}
	if v, ok := p.getLabel(labels, LabelHookPreStop); ok {
		cl.Hooks.PreStop = v
	}

	// Parse notification settings
	if v, ok := p.getLabel(labels, LabelNotifyLevels); ok {
		cl.Notify.Levels = p.parseList(v)
	}
	if v, ok := p.getLabel(labels, LabelNotifyWebhook); ok {
		cl.Notify.Webhook = v
	}

	// Parse rollback settings
	if v, ok := p.getLabel(labels, LabelRollbackEnable); ok {
		cl.Rollback.Enable = p.parseBool(v)
	}
	if v, ok := p.getLabel(labels, LabelRollbackOnHealthFailure); ok {
		cl.Rollback.OnHealthFailure = p.parseBool(v)
	}

	return cl, nil
}

// getLabel retrieves a label value by key with the configured prefix
func (p *LabelParser) getLabel(labels map[string]string, key string) (string, bool) {
	fullKey := p.prefix + "." + key
	v, ok := labels[fullKey]
	return v, ok
}

// parseBool parses a boolean value from a string
func (p *LabelParser) parseBool(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "true" || v == "yes" || v == "1" || v == "on"
}

// parseList parses a comma-separated list
func (p *LabelParser) parseList(v string) []string {
	parts := strings.Split(v, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

// parseWindows parses update window labels
func (p *LabelParser) parseWindows(labels map[string]string) ([]UpdateWindow, error) {
	var windows []UpdateWindow

	// Check for single window (without index)
	if days, ok := p.getLabel(labels, LabelWindowDays); ok {
		window := UpdateWindow{
			Days: p.parseList(days),
		}
		if start, ok := p.getLabel(labels, LabelWindowStart); ok {
			window.Start = start
		}
		if end, ok := p.getLabel(labels, LabelWindowEnd); ok {
			window.End = end
		}
		if tz, ok := p.getLabel(labels, LabelWindowTimezone); ok {
			window.Timezone = tz
		}
		windows = append(windows, window)
	}

	// Check for indexed windows (e.g., window.1.days, window.2.days)
	for i := 1; i <= 10; i++ { // Support up to 10 windows
		daysKey := fmt.Sprintf("window.%d.days", i)
		if days, ok := p.getLabel(labels, daysKey); ok {
			window := UpdateWindow{
				Days: p.parseList(days),
			}
			startKey := fmt.Sprintf("window.%d.start", i)
			if start, ok := p.getLabel(labels, startKey); ok {
				window.Start = start
			}
			endKey := fmt.Sprintf("window.%d.end", i)
			if end, ok := p.getLabel(labels, endKey); ok {
				window.End = end
			}
			tzKey := fmt.Sprintf("window.%d.timezone", i)
			if tz, ok := p.getLabel(labels, tzKey); ok {
				window.Timezone = tz
			}
			windows = append(windows, window)
		}
	}

	return windows, nil
}

// Validate validates the parsed labels
func (cl *ContainerLabels) Validate() error {
	validModes := map[string]bool{"auto": true, "notify": true, "manual": true}
	if !validModes[cl.Mode] {
		return fmt.Errorf("invalid mode '%s': must be 'auto', 'notify', or 'manual'", cl.Mode)
	}

	validHealthTypes := map[string]bool{"http": true, "tcp": true, "command": true, "none": true}
	if !validHealthTypes[cl.HealthCheck.Type] {
		return fmt.Errorf("invalid healthcheck type '%s': must be 'http', 'tcp', 'command', or 'none'", cl.HealthCheck.Type)
	}

	for i, window := range cl.Windows {
		if err := validateWindow(window); err != nil {
			return fmt.Errorf("window[%d]: %w", i, err)
		}
	}

	return nil
}

// validateWindow validates a single update window
func validateWindow(w UpdateWindow) error {
	if len(w.Days) == 0 {
		return fmt.Errorf("days cannot be empty")
	}

	validDays := map[string]bool{
		"monday": true, "tuesday": true, "wednesday": true,
		"thursday": true, "friday": true, "saturday": true, "sunday": true,
		"*": true,
	}
	for _, day := range w.Days {
		if !validDays[strings.ToLower(day)] {
			return fmt.Errorf("invalid day '%s'", day)
		}
	}

	if w.Start != "" {
		if _, err := time.Parse("15:04", w.Start); err != nil {
			return fmt.Errorf("invalid start time '%s': must be in HH:MM format", w.Start)
		}
	}

	if w.End != "" {
		if _, err := time.Parse("15:04", w.End); err != nil {
			return fmt.Errorf("invalid end time '%s': must be in HH:MM format", w.End)
		}
	}

	if w.Timezone != "" {
		if _, err := time.LoadLocation(w.Timezone); err != nil {
			return fmt.Errorf("invalid timezone '%s': %w", w.Timezone, err)
		}
	}

	return nil
}

// IsInWindow checks if the current time is within any of the configured update windows
func (cl *ContainerLabels) IsInWindow(t time.Time) bool {
	// If no windows are configured, always allow updates
	if len(cl.Windows) == 0 {
		return true
	}

	for _, window := range cl.Windows {
		if isInWindow(t, window) {
			return true
		}
	}

	return false
}

// isInWindow checks if a time is within a specific window
func isInWindow(t time.Time, w UpdateWindow) bool {
	// Load timezone
	loc := time.Local
	if w.Timezone != "" {
		if l, err := time.LoadLocation(w.Timezone); err == nil {
			loc = l
		}
	}
	t = t.In(loc)

	// Check day of week
	dayName := strings.ToLower(t.Weekday().String())
	dayMatch := false
	for _, day := range w.Days {
		if strings.ToLower(day) == "*" || strings.ToLower(day) == dayName {
			dayMatch = true
			break
		}
	}
	if !dayMatch {
		return false
	}

	// Check time range
	if w.Start == "" && w.End == "" {
		return true // All day
	}

	currentTime := t.Format("15:04")
	start := w.Start
	end := w.End

	if start == "" {
		start = "00:00"
	}
	if end == "" {
		end = "23:59"
	}

	// Handle overnight windows (e.g., 22:00 - 04:00)
	if start > end {
		return currentTime >= start || currentTime <= end
	}

	return currentTime >= start && currentTime <= end
}

// MergeWithDefaults merges container labels with global default policy
func (cl *ContainerLabels) MergeWithDefaults(defaults DefaultPolicyConfig) {
	// Only apply defaults if not explicitly set in labels
	if cl.Mode == "" {
		cl.Mode = defaults.UpdateMode
	}
	if cl.VersionConstraint == "" {
		cl.VersionConstraint = defaults.VersionConstraint
	}
	// Rollback defaults are already set in Parse()
}

// ToLabels converts ContainerLabels back to Docker labels
func (cl *ContainerLabels) ToLabels(prefix string) map[string]string {
	if prefix == "" {
		prefix = DefaultLabelPrefix
	}

	labels := make(map[string]string)

	labels[prefix+"."+LabelEnable] = strconv.FormatBool(cl.Enable)
	labels[prefix+"."+LabelMode] = cl.Mode

	if cl.VersionConstraint != "" {
		labels[prefix+"."+LabelVersionConstraint] = cl.VersionConstraint
	}
	if cl.Registry != "" {
		labels[prefix+"."+LabelRegistry] = cl.Registry
	}

	// Add first window (non-indexed)
	if len(cl.Windows) > 0 {
		w := cl.Windows[0]
		labels[prefix+"."+LabelWindowDays] = strings.Join(w.Days, ",")
		if w.Start != "" {
			labels[prefix+"."+LabelWindowStart] = w.Start
		}
		if w.End != "" {
			labels[prefix+"."+LabelWindowEnd] = w.End
		}
		if w.Timezone != "" {
			labels[prefix+"."+LabelWindowTimezone] = w.Timezone
		}
	}

	// Add health check labels
	if cl.HealthCheck.Type != "none" {
		labels[prefix+"."+LabelHealthcheckType] = cl.HealthCheck.Type
		if cl.HealthCheck.Endpoint != "" {
			labels[prefix+"."+LabelHealthcheckEndpoint] = cl.HealthCheck.Endpoint
		}
		labels[prefix+"."+LabelHealthcheckTimeout] = cl.HealthCheck.Timeout.String()
		labels[prefix+"."+LabelHealthcheckInterval] = cl.HealthCheck.Interval.String()
		labels[prefix+"."+LabelHealthcheckRetries] = strconv.Itoa(cl.HealthCheck.Retries)
	}

	// Add hooks
	if cl.Hooks.PreUpdate != "" {
		labels[prefix+"."+LabelHookPreUpdate] = cl.Hooks.PreUpdate
	}
	if cl.Hooks.PostUpdate != "" {
		labels[prefix+"."+LabelHookPostUpdate] = cl.Hooks.PostUpdate
	}
	if cl.Hooks.PreStop != "" {
		labels[prefix+"."+LabelHookPreStop] = cl.Hooks.PreStop
	}

	// Add notification settings
	if len(cl.Notify.Levels) > 0 {
		labels[prefix+"."+LabelNotifyLevels] = strings.Join(cl.Notify.Levels, ",")
	}
	if cl.Notify.Webhook != "" {
		labels[prefix+"."+LabelNotifyWebhook] = cl.Notify.Webhook
	}

	// Add rollback settings
	labels[prefix+"."+LabelRollbackEnable] = strconv.FormatBool(cl.Rollback.Enable)
	labels[prefix+"."+LabelRollbackOnHealthFailure] = strconv.FormatBool(cl.Rollback.OnHealthFailure)

	return labels
}
