package unit

import (
	"testing"

	"github.com/docker-automation/dockup/internal/config"
)

func TestLabelParsing(t *testing.T) {
	parser := config.NewLabelParser("docker.auto-update")

	tests := []struct {
		name     string
		labels   map[string]string
		expected *config.ContainerLabels
	}{
		{
			name:   "empty labels",
			labels: map[string]string{},
			expected: &config.ContainerLabels{
				Enable: false,
				Mode:   "notify",
			},
		},
		{
			name: "basic enable",
			labels: map[string]string{
				"docker.auto-update.enable": "true",
				"docker.auto-update.mode":   "auto",
			},
			expected: &config.ContainerLabels{
				Enable: true,
				Mode:   "auto",
			},
		},
		{
			name: "with version constraint",
			labels: map[string]string{
				"docker.auto-update.enable":             "true",
				"docker.auto-update.version-constraint": "~1.2",
			},
			expected: &config.ContainerLabels{
				Enable:            true,
				VersionConstraint: "~1.2",
			},
		},
		{
			name: "with update window",
			labels: map[string]string{
				"docker.auto-update.enable":          "true",
				"docker.auto-update.window.days":     "monday,tuesday,wednesday",
				"docker.auto-update.window.start":    "02:00",
				"docker.auto-update.window.end":      "04:00",
				"docker.auto-update.window.timezone": "America/New_York",
			},
			expected: &config.ContainerLabels{
				Enable: true,
				Windows: []config.UpdateWindow{
					{
						Days:     []string{"monday", "tuesday", "wednesday"},
						Start:    "02:00",
						End:      "04:00",
						Timezone: "America/New_York",
					},
				},
			},
		},
		{
			name: "with health check",
			labels: map[string]string{
				"docker.auto-update.enable":               "true",
				"docker.auto-update.healthcheck.type":     "http",
				"docker.auto-update.healthcheck.endpoint": "http://localhost:8080/health",
				"docker.auto-update.healthcheck.timeout":  "30s",
			},
			expected: &config.ContainerLabels{
				Enable: true,
				HealthCheck: config.HealthCheckConfig{
					Type:     "http",
					Endpoint: "http://localhost:8080/health",
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := parser.Parse(test.labels)
			if err != nil {
				t.Fatalf("failed to parse labels: %v", err)
			}

			if result.Enable != test.expected.Enable {
				t.Errorf("expected Enable=%v, got %v", test.expected.Enable, result.Enable)
			}

			if test.expected.Mode != "" && result.Mode != test.expected.Mode {
				t.Errorf("expected Mode=%s, got %s", test.expected.Mode, result.Mode)
			}

			if test.expected.VersionConstraint != "" && result.VersionConstraint != test.expected.VersionConstraint {
				t.Errorf("expected VersionConstraint=%s, got %s", test.expected.VersionConstraint, result.VersionConstraint)
			}

			if len(test.expected.Windows) > 0 {
				if len(result.Windows) != len(test.expected.Windows) {
					t.Errorf("expected %d windows, got %d", len(test.expected.Windows), len(result.Windows))
				}
			}

			if test.expected.HealthCheck.Type != "" {
				if result.HealthCheck.Type != test.expected.HealthCheck.Type {
					t.Errorf("expected HealthCheck.Type=%s, got %s", test.expected.HealthCheck.Type, result.HealthCheck.Type)
				}
			}
		})
	}
}

func TestLabelValidation(t *testing.T) {
	parser := config.NewLabelParser("docker.auto-update")

	// Valid labels
	labels := map[string]string{
		"docker.auto-update.enable": "true",
		"docker.auto-update.mode":   "auto",
	}

	result, err := parser.Parse(labels)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := result.Validate(); err != nil {
		t.Errorf("expected valid labels, got error: %v", err)
	}

	// Invalid mode
	result.Mode = "invalid"
	if err := result.Validate(); err == nil {
		t.Error("expected error for invalid mode")
	}

	// Invalid health check type
	result.Mode = "auto"
	result.HealthCheck.Type = "invalid"
	if err := result.Validate(); err == nil {
		t.Error("expected error for invalid health check type")
	}
}

func TestBoolParsing(t *testing.T) {
	parser := config.NewLabelParser("docker.auto-update")

	trueValues := []string{"true", "True", "TRUE", "yes", "Yes", "1", "on"}
	falseValues := []string{"false", "False", "FALSE", "no", "No", "0", "off"}

	for _, v := range trueValues {
		labels := map[string]string{
			"docker.auto-update.enable": v,
		}
		result, _ := parser.Parse(labels)
		if !result.Enable {
			t.Errorf("expected true for '%s', got false", v)
		}
	}

	for _, v := range falseValues {
		labels := map[string]string{
			"docker.auto-update.enable": v,
		}
		result, _ := parser.Parse(labels)
		if result.Enable {
			t.Errorf("expected false for '%s', got true", v)
		}
	}
}

func TestMultipleWindows(t *testing.T) {
	parser := config.NewLabelParser("docker.auto-update")

	labels := map[string]string{
		"docker.auto-update.enable":             "true",
		"docker.auto-update.window.1.days":      "monday,tuesday,wednesday,thursday,friday",
		"docker.auto-update.window.1.start":     "02:00",
		"docker.auto-update.window.1.end":       "04:00",
		"docker.auto-update.window.2.days":      "saturday,sunday",
		"docker.auto-update.window.2.start":     "00:00",
		"docker.auto-update.window.2.end":       "23:59",
	}

	result, err := parser.Parse(labels)
	if err != nil {
		t.Fatalf("failed to parse labels: %v", err)
	}

	if len(result.Windows) != 2 {
		t.Errorf("expected 2 windows, got %d", len(result.Windows))
	}
}
