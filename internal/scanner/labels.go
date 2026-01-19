// Package scanner provides label extraction and validation utilities.
package scanner

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/docker-automation/dockup/internal/models"
)

// LabelExtractor extracts and validates container labels
type LabelExtractor struct {
	prefix string
}

// NewLabelExtractor creates a new label extractor with the given prefix
func NewLabelExtractor(prefix string) *LabelExtractor {
	if prefix == "" {
		prefix = "docker.auto-update"
	}
	return &LabelExtractor{prefix: prefix}
}

// ExtractedLabels represents extracted and validated labels
type ExtractedLabels struct {
	// All labels with the prefix
	All map[string]string `json:"all"`

	// Parsed core settings
	Enable            bool   `json:"enable"`
	Mode              string `json:"mode"`
	VersionConstraint string `json:"version_constraint"`
	Registry          string `json:"registry"`

	// Update windows (parsed)
	Windows []ParsedWindow `json:"windows"`

	// Health check settings
	HealthCheck ParsedHealthCheck `json:"health_check"`

	// Hooks
	Hooks ParsedHooks `json:"hooks"`

	// Notification settings
	Notify ParsedNotify `json:"notify"`

	// Rollback settings
	Rollback ParsedRollback `json:"rollback"`

	// Validation errors
	Errors []LabelError `json:"errors,omitempty"`
}

// ParsedWindow represents a parsed update window
type ParsedWindow struct {
	Index    int           `json:"index"`
	Days     []time.Weekday `json:"days"`
	AllDays  bool          `json:"all_days"`
	Start    time.Time     `json:"start"`
	End      time.Time     `json:"end"`
	Timezone *time.Location `json:"timezone"`
	Raw      WindowRaw     `json:"raw"`
}

// WindowRaw contains raw window label values
type WindowRaw struct {
	Days     string `json:"days"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Timezone string `json:"timezone"`
}

// ParsedHealthCheck represents parsed health check settings
type ParsedHealthCheck struct {
	Type     string        `json:"type"`
	Endpoint string        `json:"endpoint"`
	Timeout  time.Duration `json:"timeout"`
	Interval time.Duration `json:"interval"`
	Retries  int           `json:"retries"`
}

// ParsedHooks represents parsed lifecycle hooks
type ParsedHooks struct {
	PreUpdate  string `json:"pre_update"`
	PostUpdate string `json:"post_update"`
	PreStop    string `json:"pre_stop"`
}

// ParsedNotify represents parsed notification settings
type ParsedNotify struct {
	Levels  []string `json:"levels"`
	Webhook string   `json:"webhook"`
}

// ParsedRollback represents parsed rollback settings
type ParsedRollback struct {
	Enable          bool `json:"enable"`
	OnHealthFailure bool `json:"on_health_failure"`
}

// LabelError represents a label validation error
type LabelError struct {
	Label   string `json:"label"`
	Value   string `json:"value"`
	Message string `json:"message"`
}

// Extract extracts all labels with the prefix and parses them
func (e *LabelExtractor) Extract(labels map[string]string) *ExtractedLabels {
	result := &ExtractedLabels{
		All:    make(map[string]string),
		Mode:   "notify",
		Enable: false,
		HealthCheck: ParsedHealthCheck{
			Type:     "none",
			Timeout:  30 * time.Second,
			Interval: 10 * time.Second,
			Retries:  3,
		},
		Rollback: ParsedRollback{
			Enable:          true,
			OnHealthFailure: true,
		},
	}

	// Extract all labels with prefix
	hasLabels := false
	for key, value := range labels {
		if strings.HasPrefix(key, e.prefix+".") {
			shortKey := strings.TrimPrefix(key, e.prefix+".")
			result.All[shortKey] = value
			hasLabels = true
		}
	}

	if !hasLabels {
		return result
	}

	// Parse core settings
	if v, ok := result.All["enable"]; ok {
		result.Enable = parseBool(v)
	} else {
		result.Enable = true // Enable by default if labels present
	}

	if v, ok := result.All["mode"]; ok {
		if !isValidMode(v) {
			result.Errors = append(result.Errors, LabelError{
				Label:   e.prefix + ".mode",
				Value:   v,
				Message: "Invalid mode. Must be 'auto', 'notify', or 'manual'",
			})
		} else {
			result.Mode = v
		}
	}

	if v, ok := result.All["version-constraint"]; ok {
		result.VersionConstraint = v
	}

	if v, ok := result.All["registry"]; ok {
		result.Registry = v
	}

	// Parse windows
	result.Windows = e.parseWindows(result.All, &result.Errors)

	// Parse health check
	e.parseHealthCheck(result)

	// Parse hooks
	if v, ok := result.All["hook.pre-update"]; ok {
		result.Hooks.PreUpdate = v
	}
	if v, ok := result.All["hook.post-update"]; ok {
		result.Hooks.PostUpdate = v
	}
	if v, ok := result.All["hook.pre-stop"]; ok {
		result.Hooks.PreStop = v
	}

	// Parse notify settings
	if v, ok := result.All["notify.levels"]; ok {
		result.Notify.Levels = parseList(v)
	}
	if v, ok := result.All["notify.webhook"]; ok {
		result.Notify.Webhook = v
	}

	// Parse rollback settings
	if v, ok := result.All["rollback.enable"]; ok {
		result.Rollback.Enable = parseBool(v)
	}
	if v, ok := result.All["rollback.on-health-failure"]; ok {
		result.Rollback.OnHealthFailure = parseBool(v)
	}

	return result
}

// parseWindows parses update window labels
func (e *LabelExtractor) parseWindows(labels map[string]string, errors *[]LabelError) []ParsedWindow {
	var windows []ParsedWindow

	// Check for single window (without index)
	if days, ok := labels["window.days"]; ok {
		window := e.parseWindow(0, days,
			labels["window.start"],
			labels["window.end"],
			labels["window.timezone"],
			errors)
		if window != nil {
			windows = append(windows, *window)
		}
	}

	// Check for indexed windows
	indexPattern := regexp.MustCompile(`^window\.(\d+)\.days$`)
	for key, days := range labels {
		matches := indexPattern.FindStringSubmatch(key)
		if matches != nil {
			index, _ := strconv.Atoi(matches[1])
			startKey := fmt.Sprintf("window.%d.start", index)
			endKey := fmt.Sprintf("window.%d.end", index)
			tzKey := fmt.Sprintf("window.%d.timezone", index)

			window := e.parseWindow(index, days,
				labels[startKey],
				labels[endKey],
				labels[tzKey],
				errors)
			if window != nil {
				windows = append(windows, *window)
			}
		}
	}

	return windows
}

// parseWindow parses a single update window
func (e *LabelExtractor) parseWindow(index int, days, start, end, tz string, errors *[]LabelError) *ParsedWindow {
	window := &ParsedWindow{
		Index: index,
		Raw: WindowRaw{
			Days:     days,
			Start:    start,
			End:      end,
			Timezone: tz,
		},
	}

	// Parse days
	if days == "*" {
		window.AllDays = true
		window.Days = []time.Weekday{
			time.Sunday, time.Monday, time.Tuesday, time.Wednesday,
			time.Thursday, time.Friday, time.Saturday,
		}
	} else {
		daysList := parseList(days)
		for _, d := range daysList {
			weekday, ok := parseWeekday(d)
			if !ok {
				*errors = append(*errors, LabelError{
					Label:   fmt.Sprintf("window.%d.days", index),
					Value:   d,
					Message: "Invalid day name",
				})
				continue
			}
			window.Days = append(window.Days, weekday)
		}
	}

	// Parse start time
	if start != "" {
		t, err := time.Parse("15:04", start)
		if err != nil {
			*errors = append(*errors, LabelError{
				Label:   fmt.Sprintf("window.%d.start", index),
				Value:   start,
				Message: "Invalid time format. Use HH:MM",
			})
		} else {
			window.Start = t
		}
	}

	// Parse end time
	if end != "" {
		t, err := time.Parse("15:04", end)
		if err != nil {
			*errors = append(*errors, LabelError{
				Label:   fmt.Sprintf("window.%d.end", index),
				Value:   end,
				Message: "Invalid time format. Use HH:MM",
			})
		} else {
			window.End = t
		}
	}

	// Parse timezone
	if tz != "" {
		loc, err := time.LoadLocation(tz)
		if err != nil {
			*errors = append(*errors, LabelError{
				Label:   fmt.Sprintf("window.%d.timezone", index),
				Value:   tz,
				Message: "Invalid timezone",
			})
		} else {
			window.Timezone = loc
		}
	}

	return window
}

// parseHealthCheck parses health check labels
func (e *LabelExtractor) parseHealthCheck(result *ExtractedLabels) {
	if v, ok := result.All["healthcheck.type"]; ok {
		if !isValidHealthCheckType(v) {
			result.Errors = append(result.Errors, LabelError{
				Label:   e.prefix + ".healthcheck.type",
				Value:   v,
				Message: "Invalid health check type. Must be 'http', 'tcp', 'command', or 'none'",
			})
		} else {
			result.HealthCheck.Type = v
		}
	}

	if v, ok := result.All["healthcheck.endpoint"]; ok {
		result.HealthCheck.Endpoint = v
	}

	if v, ok := result.All["healthcheck.timeout"]; ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			result.Errors = append(result.Errors, LabelError{
				Label:   e.prefix + ".healthcheck.timeout",
				Value:   v,
				Message: "Invalid duration format",
			})
		} else {
			result.HealthCheck.Timeout = d
		}
	}

	if v, ok := result.All["healthcheck.interval"]; ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			result.Errors = append(result.Errors, LabelError{
				Label:   e.prefix + ".healthcheck.interval",
				Value:   v,
				Message: "Invalid duration format",
			})
		} else {
			result.HealthCheck.Interval = d
		}
	}

	if v, ok := result.All["healthcheck.retries"]; ok {
		n, err := strconv.Atoi(v)
		if err != nil {
			result.Errors = append(result.Errors, LabelError{
				Label:   e.prefix + ".healthcheck.retries",
				Value:   v,
				Message: "Invalid number",
			})
		} else {
			result.HealthCheck.Retries = n
		}
	}
}

// HasErrors returns true if there are validation errors
func (el *ExtractedLabels) HasErrors() bool {
	return len(el.Errors) > 0
}

// IsEnabled returns true if auto-update is enabled
func (el *ExtractedLabels) IsEnabled() bool {
	return el.Enable
}

// Helper functions

func parseBool(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "true" || v == "yes" || v == "1" || v == "on"
}

func parseList(v string) []string {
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

func parseWeekday(s string) (time.Weekday, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	days := map[string]time.Weekday{
		"sunday":    time.Sunday,
		"monday":    time.Monday,
		"tuesday":   time.Tuesday,
		"wednesday": time.Wednesday,
		"thursday":  time.Thursday,
		"friday":    time.Friday,
		"saturday":  time.Saturday,
		"sun":       time.Sunday,
		"mon":       time.Monday,
		"tue":       time.Tuesday,
		"wed":       time.Wednesday,
		"thu":       time.Thursday,
		"fri":       time.Friday,
		"sat":       time.Saturday,
	}
	day, ok := days[s]
	return day, ok
}

func isValidMode(mode string) bool {
	return mode == "auto" || mode == "notify" || mode == "manual"
}

func isValidHealthCheckType(t string) bool {
	return t == "http" || t == "tcp" || t == "command" || t == "none"
}

// GenerateLabelExample generates example labels for a given configuration
func GenerateLabelExample(prefix string) string {
	return fmt.Sprintf(`labels:
  - "%s.enable=true"
  - "%s.mode=auto"
  - "%s.version-constraint=~1.2"
  - "%s.window.days=monday,tuesday,wednesday,thursday,friday"
  - "%s.window.start=02:00"
  - "%s.window.end=04:00"
  - "%s.window.timezone=America/New_York"
  - "%s.healthcheck.type=http"
  - "%s.healthcheck.endpoint=http://localhost:8080/health"
  - "%s.healthcheck.timeout=30s"
  - "%s.rollback.enable=true"`,
		prefix, prefix, prefix, prefix, prefix, prefix, prefix, prefix, prefix, prefix, prefix)
}
