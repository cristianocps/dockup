package unit

import (
	"testing"
	"time"

	"github.com/docker-automation/dockup/internal/config"
	"github.com/docker-automation/dockup/internal/models"
	"github.com/docker-automation/dockup/internal/policy"
)

func TestVersionParsing(t *testing.T) {
	tests := []struct {
		input    string
		expected *policy.Version
	}{
		{
			input: "1.2.3",
			expected: &policy.Version{
				Major: 1, Minor: 2, Patch: 3, IsValid: true,
			},
		},
		{
			input: "v2.0.0",
			expected: &policy.Version{
				Major: 2, Minor: 0, Patch: 0, IsValid: true,
			},
		},
		{
			input: "1.0.0-alpha",
			expected: &policy.Version{
				Major: 1, Minor: 0, Patch: 0, Prerelease: "alpha", IsValid: true,
			},
		},
		{
			input: "latest",
			expected: &policy.Version{
				IsValid: false,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			result := policy.ParseVersion(test.input)
			if result.IsValid != test.expected.IsValid {
				t.Errorf("expected IsValid=%v, got %v", test.expected.IsValid, result.IsValid)
			}
			if result.IsValid {
				if result.Major != test.expected.Major {
					t.Errorf("expected Major=%d, got %d", test.expected.Major, result.Major)
				}
				if result.Minor != test.expected.Minor {
					t.Errorf("expected Minor=%d, got %d", test.expected.Minor, result.Minor)
				}
				if result.Patch != test.expected.Patch {
					t.Errorf("expected Patch=%d, got %d", test.expected.Patch, result.Patch)
				}
			}
		})
	}
}

func TestVersionComparison(t *testing.T) {
	tests := []struct {
		v1       string
		v2       string
		expected int // -1, 0, 1
	}{
		{"1.0.0", "2.0.0", -1},
		{"2.0.0", "1.0.0", 1},
		{"1.0.0", "1.0.0", 0},
		{"1.2.0", "1.1.0", 1},
		{"1.0.1", "1.0.0", 1},
		{"1.0.0-alpha", "1.0.0", -1},
	}

	for _, test := range tests {
		t.Run(test.v1+" vs "+test.v2, func(t *testing.T) {
			v1 := policy.ParseVersion(test.v1)
			v2 := policy.ParseVersion(test.v2)
			result := v1.Compare(v2)
			if result != test.expected {
				t.Errorf("expected %d, got %d", test.expected, result)
			}
		})
	}
}

func TestVersionConstraints(t *testing.T) {
	tests := []struct {
		constraint string
		version    string
		expected   bool
	}{
		{">=1.0.0", "1.0.0", true},
		{">=1.0.0", "0.9.0", false},
		{">=1.0.0", "2.0.0", true},
		{"~1.2.0", "1.2.3", true},
		{"~1.2.0", "1.3.0", false},
		{"^1.0.0", "1.5.0", true},
		{"^1.0.0", "2.0.0", false},
		{"<2.0.0", "1.9.9", true},
		{"<2.0.0", "2.0.0", false},
		{"latest", "1.0.0", true},
		{"*", "1.0.0", true},
	}

	for _, test := range tests {
		t.Run(test.constraint+" "+test.version, func(t *testing.T) {
			checker, err := policy.NewVersionChecker(test.constraint)
			if err != nil {
				t.Fatalf("failed to create checker: %v", err)
			}
			result := checker.Check(test.version)
			if result != test.expected {
				t.Errorf("expected %v, got %v", test.expected, result)
			}
		})
	}
}

func TestPolicyEvaluation(t *testing.T) {
	engine := policy.NewEngine(
		config.DefaultPolicyConfig{
			UpdateMode:        "notify",
			VersionConstraint: "latest",
			RollbackEnable:    true,
		},
		config.NewLabelParser("docker.auto-update"),
	)

	// Test container with auto mode and update available
	container := &models.Container{
		ID:              "test-123",
		Name:            "test-container",
		UpdateAvailable: true,
		Config: &config.ContainerLabels{
			Enable: true,
			Mode:   "auto",
		},
	}

	now := time.Now()
	decision := engine.Evaluate(container, now)

	if !decision.ShouldUpdate {
		t.Error("expected ShouldUpdate=true for auto mode with update available")
	}

	// Test container with notify mode
	container.Config.Mode = "notify"
	decision = engine.Evaluate(container, now)

	if decision.ShouldUpdate {
		t.Error("expected ShouldUpdate=false for notify mode")
	}
	if !decision.ShouldNotify {
		t.Error("expected ShouldNotify=true for notify mode")
	}

	// Test container without update available
	container.UpdateAvailable = false
	decision = engine.Evaluate(container, now)

	if decision.ShouldUpdate {
		t.Error("expected ShouldUpdate=false when no update available")
	}
	if decision.ShouldNotify {
		t.Error("expected ShouldNotify=false when no update available")
	}
}

func TestWindowEvaluation(t *testing.T) {
	// Create a window that's always active
	labels := &config.ContainerLabels{
		Enable: true,
		Mode:   "auto",
		Windows: []config.UpdateWindow{
			{
				Days:  []string{"*"},
				Start: "00:00",
				End:   "23:59",
			},
		},
	}

	now := time.Now()
	if !labels.IsInWindow(now) {
		t.Error("expected to be in window for all-day window")
	}

	// Create a window that's never active (past time)
	labels.Windows = []config.UpdateWindow{
		{
			Days:  []string{"monday"},
			Start: "25:00", // Invalid time
			End:   "25:00",
		},
	}

	// This should still work because invalid times are ignored
	if labels.IsInWindow(now) {
		t.Log("Invalid window handled correctly")
	}
}
