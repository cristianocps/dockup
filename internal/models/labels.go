// Package models contains label schema definitions.
package models

// LabelSchema defines the complete label schema for container configuration
var LabelSchema = map[string]LabelDefinition{
	"enable": {
		Key:         "enable",
		Type:        LabelTypeBool,
		Default:     "true",
		Description: "Enable or disable auto-updates for this container",
	},
	"mode": {
		Key:         "mode",
		Type:        LabelTypeString,
		Default:     "notify",
		ValidValues: []string{"auto", "notify", "manual"},
		Description: "Update mode: auto (automatic updates), notify (only notify), manual (only show in dashboard)",
	},
	"version-constraint": {
		Key:         "version-constraint",
		Type:        LabelTypeString,
		Default:     "latest",
		Description: "Version constraint for updates (e.g., ~1.2, >=1.0.0 <2.0.0, latest)",
	},
	"registry": {
		Key:         "registry",
		Type:        LabelTypeString,
		Description: "Registry name to use from global configuration",
	},
	"window.days": {
		Key:         "window.days",
		Type:        LabelTypeList,
		Default:     "*",
		Description: "Days when updates are allowed (e.g., monday,tuesday,friday or * for all)",
	},
	"window.start": {
		Key:         "window.start",
		Type:        LabelTypeTime,
		Default:     "00:00",
		Description: "Start time for update window (HH:MM format)",
	},
	"window.end": {
		Key:         "window.end",
		Type:        LabelTypeTime,
		Default:     "23:59",
		Description: "End time for update window (HH:MM format)",
	},
	"window.timezone": {
		Key:         "window.timezone",
		Type:        LabelTypeString,
		Default:     "Local",
		Description: "Timezone for update window (e.g., America/New_York, UTC)",
	},
	"healthcheck.type": {
		Key:         "healthcheck.type",
		Type:        LabelTypeString,
		Default:     "none",
		ValidValues: []string{"http", "tcp", "command", "none"},
		Description: "Type of health check to perform after update",
	},
	"healthcheck.endpoint": {
		Key:         "healthcheck.endpoint",
		Type:        LabelTypeString,
		Description: "Health check endpoint (URL for HTTP, address for TCP, command for command)",
	},
	"healthcheck.timeout": {
		Key:         "healthcheck.timeout",
		Type:        LabelTypeDuration,
		Default:     "30s",
		Description: "Timeout for health check",
	},
	"healthcheck.interval": {
		Key:         "healthcheck.interval",
		Type:        LabelTypeDuration,
		Default:     "10s",
		Description: "Interval between health check retries",
	},
	"healthcheck.retries": {
		Key:         "healthcheck.retries",
		Type:        LabelTypeInt,
		Default:     "3",
		Description: "Number of health check retries before rollback",
	},
	"hook.pre-update": {
		Key:         "hook.pre-update",
		Type:        LabelTypeString,
		Description: "Command to run before update",
	},
	"hook.post-update": {
		Key:         "hook.post-update",
		Type:        LabelTypeString,
		Description: "Command to run after successful update",
	},
	"hook.pre-stop": {
		Key:         "hook.pre-stop",
		Type:        LabelTypeString,
		Description: "Command to run before stopping container",
	},
	"notify.levels": {
		Key:         "notify.levels",
		Type:        LabelTypeList,
		Default:     "major,minor,patch",
		Description: "Update severity levels to notify about",
	},
	"notify.webhook": {
		Key:         "notify.webhook",
		Type:        LabelTypeString,
		Description: "Custom webhook URL for this container (overrides global)",
	},
	"rollback.enable": {
		Key:         "rollback.enable",
		Type:        LabelTypeBool,
		Default:     "true",
		Description: "Enable automatic rollback on failure",
	},
	"rollback.on-health-failure": {
		Key:         "rollback.on-health-failure",
		Type:        LabelTypeBool,
		Default:     "true",
		Description: "Rollback if health check fails after update",
	},
}

// LabelDefinition defines a single label's schema
type LabelDefinition struct {
	Key         string    `json:"key"`
	Type        LabelType `json:"type"`
	Default     string    `json:"default,omitempty"`
	ValidValues []string  `json:"valid_values,omitempty"`
	Description string    `json:"description"`
	Required    bool      `json:"required,omitempty"`
}

// LabelType represents the data type of a label value
type LabelType string

const (
	LabelTypeString   LabelType = "string"
	LabelTypeBool     LabelType = "bool"
	LabelTypeInt      LabelType = "int"
	LabelTypeDuration LabelType = "duration"
	LabelTypeTime     LabelType = "time"
	LabelTypeList     LabelType = "list"
)

// GetLabelHelp returns help text for all available labels
func GetLabelHelp(prefix string) []LabelHelp {
	var help []LabelHelp
	for _, def := range LabelSchema {
		fullKey := prefix + "." + def.Key
		help = append(help, LabelHelp{
			FullKey:     fullKey,
			Type:        string(def.Type),
			Default:     def.Default,
			ValidValues: def.ValidValues,
			Description: def.Description,
			Required:    def.Required,
		})
	}
	return help
}

// LabelHelp represents help information for a label
type LabelHelp struct {
	FullKey     string   `json:"full_key"`
	Type        string   `json:"type"`
	Default     string   `json:"default,omitempty"`
	ValidValues []string `json:"valid_values,omitempty"`
	Description string   `json:"description"`
	Required    bool     `json:"required,omitempty"`
	Example     string   `json:"example,omitempty"`
}

// GenerateExampleLabels generates example Docker labels
func GenerateExampleLabels(prefix string) map[string]string {
	return map[string]string{
		prefix + ".enable":                    "true",
		prefix + ".mode":                      "auto",
		prefix + ".version-constraint":        "~1.2",
		prefix + ".window.days":               "monday,tuesday,wednesday,thursday,friday",
		prefix + ".window.start":              "02:00",
		prefix + ".window.end":                "04:00",
		prefix + ".window.timezone":           "America/New_York",
		prefix + ".healthcheck.type":          "http",
		prefix + ".healthcheck.endpoint":      "http://localhost:8080/health",
		prefix + ".healthcheck.timeout":       "30s",
		prefix + ".rollback.enable":           "true",
		prefix + ".rollback.on-health-failure": "true",
	}
}
