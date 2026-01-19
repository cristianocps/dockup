// Package policy provides the update decision engine for container updates.
package policy

import (
	"strings"
	"time"

	"github.com/docker-automation/dockup/internal/config"
	"github.com/docker-automation/dockup/internal/models"
)

// Engine evaluates policies to decide if containers should be updated
type Engine struct {
	defaultPolicy config.DefaultPolicyConfig
	labelParser   *config.LabelParser
}

// NewEngine creates a new policy engine
func NewEngine(defaultPolicy config.DefaultPolicyConfig, labelParser *config.LabelParser) *Engine {
	return &Engine{
		defaultPolicy: defaultPolicy,
		labelParser:   labelParser,
	}
}

// Decision represents the decision made by the policy engine
type Decision struct {
	// ShouldUpdate indicates if the update should proceed
	ShouldUpdate bool `json:"should_update"`

	// ShouldNotify indicates if a notification should be sent
	ShouldNotify bool `json:"should_notify"`

	// ShouldQueue indicates if the update should be queued for later
	ShouldQueue bool `json:"should_queue"`

	// Reason explains the decision
	Reason string `json:"reason"`

	// BlockedBy explains what blocked the update (if any)
	BlockedBy string `json:"blocked_by,omitempty"`

	// NextWindow is when the next update window opens (if queued)
	NextWindow *time.Time `json:"next_window,omitempty"`

	// VersionType is the type of version change (major/minor/patch)
	VersionType models.VersionType `json:"version_type"`

	// Container is the container being evaluated
	Container *models.Container `json:"-"`
}

// Evaluate evaluates the update policy for a container
func (e *Engine) Evaluate(container *models.Container, now time.Time) *Decision {
	decision := &Decision{
		Container: container,
	}

	// Check if update is enabled
	if !container.IsUpdateEnabled() {
		decision.Reason = "Auto-update not enabled for this container"
		return decision
	}

	// Check if update is available
	if !container.UpdateAvailable {
		decision.Reason = "No update available"
		return decision
	}

	// Determine version type if possible
	if container.LatestImage != nil {
		decision.VersionType = determineVersionType(
			container.ImageRef.Tag,
			container.LatestImage.Tag,
		)
	}

	// Check version constraint
	if container.Config != nil && container.Config.VersionConstraint != "" {
		if !e.checkVersionConstraint(container) {
			decision.Reason = "Update blocked by version constraint"
			decision.BlockedBy = "version_constraint"
			decision.ShouldNotify = container.IsNotifyOnly() || container.IsAutoUpdate()
			return decision
		}
	}

	// Check update window
	if container.Config != nil && len(container.Config.Windows) > 0 {
		if !container.Config.IsInWindow(now) {
			decision.ShouldQueue = true
			decision.Reason = "Update available but outside update window"
			decision.BlockedBy = "update_window"
			decision.ShouldNotify = true

			// Calculate next window
			nextWindow := e.calculateNextWindow(container.Config.Windows, now)
			decision.NextWindow = nextWindow

			return decision
		}
	}

	// Evaluate based on mode
	switch container.Config.Mode {
	case "auto":
		decision.ShouldUpdate = true
		decision.ShouldNotify = true
		decision.Reason = "Automatic update scheduled"

	case "notify":
		decision.ShouldUpdate = false
		decision.ShouldNotify = true
		decision.Reason = "Notification only mode"

	case "manual":
		decision.ShouldUpdate = false
		decision.ShouldNotify = false
		decision.Reason = "Manual mode - no automatic action"

	default:
		decision.ShouldUpdate = false
		decision.ShouldNotify = true
		decision.Reason = "Unknown mode, defaulting to notify"
	}

	return decision
}

// EvaluateManualUpdate checks if a manual update is allowed
func (e *Engine) EvaluateManualUpdate(container *models.Container) *Decision {
	decision := &Decision{
		Container: container,
	}

	// Manual updates always allowed if update is available
	if !container.UpdateAvailable {
		decision.Reason = "No update available"
		return decision
	}

	// Check version constraint even for manual updates
	if container.Config != nil && container.Config.VersionConstraint != "" {
		if !e.checkVersionConstraint(container) {
			decision.Reason = "Update blocked by version constraint"
			decision.BlockedBy = "version_constraint"
			return decision
		}
	}

	decision.ShouldUpdate = true
	decision.Reason = "Manual update approved"
	return decision
}

// checkVersionConstraint checks if the update matches the version constraint
func (e *Engine) checkVersionConstraint(container *models.Container) bool {
	constraint := container.Config.VersionConstraint

	// Handle special cases
	if constraint == "" || constraint == "latest" || constraint == "*" {
		return true
	}

	// Parse and check semantic version constraint
	if container.LatestImage != nil {
		newTag := container.LatestImage.Tag
		if newTag == "" {
			return true // Can't check without tag
		}

		// Parse constraint and check
		checker, err := NewVersionChecker(constraint)
		if err != nil {
			// If we can't parse the constraint, allow the update
			return true
		}

		return checker.Check(newTag)
	}

	return true
}

// calculateNextWindow calculates when the next update window opens
func (e *Engine) calculateNextWindow(windows []config.UpdateWindow, now time.Time) *time.Time {
	if len(windows) == 0 {
		return nil
	}

	// Find the next window that opens
	var nearestWindow *time.Time

	for _, w := range windows {
		nextOpen := calculateWindowOpen(w, now)
		if nextOpen != nil {
			if nearestWindow == nil || nextOpen.Before(*nearestWindow) {
				nearestWindow = nextOpen
			}
		}
	}

	return nearestWindow
}

// calculateWindowOpen calculates when a specific window opens next
func calculateWindowOpen(w config.UpdateWindow, now time.Time) *time.Time {
	loc := time.Local
	if w.Timezone != "" {
		if l, err := time.LoadLocation(w.Timezone); err == nil {
			loc = l
		}
	}

	now = now.In(loc)

	// Parse start time
	startTime := "00:00"
	if w.Start != "" {
		startTime = w.Start
	}

	// Check next 7 days
	for i := 0; i < 7; i++ {
		checkDate := now.AddDate(0, 0, i)
		dayName := strings.ToLower(checkDate.Weekday().String())

		// Check if this day is in the window
		dayMatch := false
		for _, day := range w.Days {
			if strings.ToLower(day) == "*" || strings.ToLower(day) == dayName {
				dayMatch = true
				break
			}
		}

		if dayMatch {
			// Parse start time for this day
			if t, err := time.Parse("15:04", startTime); err == nil {
				windowStart := time.Date(
					checkDate.Year(), checkDate.Month(), checkDate.Day(),
					t.Hour(), t.Minute(), 0, 0, loc,
				)

				// If it's today and the window hasn't started yet, or it's a future day
				if windowStart.After(now) {
					return &windowStart
				}
			}
		}
	}

	return nil
}

// BatchEvaluate evaluates policies for multiple containers
func (e *Engine) BatchEvaluate(containers []*models.Container, now time.Time) []*Decision {
	decisions := make([]*Decision, len(containers))
	for i, container := range containers {
		decisions[i] = e.Evaluate(container, now)
	}
	return decisions
}

// FilterUpdateable returns containers that should be updated now
func (e *Engine) FilterUpdateable(containers []*models.Container, now time.Time) []*models.Container {
	var updateable []*models.Container
	for _, container := range containers {
		decision := e.Evaluate(container, now)
		if decision.ShouldUpdate {
			updateable = append(updateable, container)
		}
	}
	return updateable
}

// FilterQueueable returns containers that should be queued for later
func (e *Engine) FilterQueueable(containers []*models.Container, now time.Time) []*models.Container {
	var queueable []*models.Container
	for _, container := range containers {
		decision := e.Evaluate(container, now)
		if decision.ShouldQueue {
			queueable = append(queueable, container)
		}
	}
	return queueable
}

// FilterNotifiable returns containers that need notification
func (e *Engine) FilterNotifiable(containers []*models.Container, now time.Time) []*models.Container {
	var notifiable []*models.Container
	for _, container := range containers {
		decision := e.Evaluate(container, now)
		if decision.ShouldNotify {
			notifiable = append(notifiable, container)
		}
	}
	return notifiable
}

// determineVersionType determines the type of version change
func determineVersionType(currentTag, newTag string) models.VersionType {
	currentVer := ParseVersion(currentTag)
	newVer := ParseVersion(newTag)

	if !currentVer.IsValid || !newVer.IsValid {
		return models.VersionTypeUnknown
	}

	if newVer.Major > currentVer.Major {
		return models.VersionTypeMajor
	}
	if newVer.Minor > currentVer.Minor {
		return models.VersionTypeMinor
	}
	if newVer.Patch > currentVer.Patch {
		return models.VersionTypePatch
	}

	return models.VersionTypeUnknown
}
