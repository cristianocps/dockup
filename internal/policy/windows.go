// Package policy provides update window evaluation.
package policy

import (
	"sort"
	"strings"
	"time"

	"github.com/docker-automation/dockup/internal/config"
)

// WindowEvaluator evaluates update windows
type WindowEvaluator struct {
	defaultTimezone *time.Location
}

// NewWindowEvaluator creates a new window evaluator
func NewWindowEvaluator(defaultTimezone string) *WindowEvaluator {
	loc := time.Local
	if defaultTimezone != "" {
		if l, err := time.LoadLocation(defaultTimezone); err == nil {
			loc = l
		}
	}
	return &WindowEvaluator{defaultTimezone: loc}
}

// WindowStatus represents the current status of update windows
type WindowStatus struct {
	// InWindow indicates if current time is within any update window
	InWindow bool `json:"in_window"`

	// CurrentWindow is the active window (if any)
	CurrentWindow *WindowInfo `json:"current_window,omitempty"`

	// NextWindow is when the next window opens
	NextWindow *WindowInfo `json:"next_window,omitempty"`

	// WindowsUntil is the duration until the next window opens
	WindowsUntil time.Duration `json:"windows_until,omitempty"`

	// CurrentTime is the evaluation time
	CurrentTime time.Time `json:"current_time"`
}

// WindowInfo represents information about an update window
type WindowInfo struct {
	Days     []string  `json:"days"`
	Start    string    `json:"start"`
	End      string    `json:"end"`
	Timezone string    `json:"timezone"`
	Opens    time.Time `json:"opens,omitempty"`
	Closes   time.Time `json:"closes,omitempty"`
}

// Evaluate evaluates the window status for a set of windows
func (e *WindowEvaluator) Evaluate(windows []config.UpdateWindow, now time.Time) *WindowStatus {
	status := &WindowStatus{
		CurrentTime: now,
	}

	if len(windows) == 0 {
		status.InWindow = true // No windows means always allowed
		return status
	}

	// Check if we're in any window
	for _, w := range windows {
		if e.isInWindow(w, now) {
			status.InWindow = true
			status.CurrentWindow = e.windowToInfo(w, now)
			break
		}
	}

	// If not in window, find next window
	if !status.InWindow {
		nextOpen := e.findNextWindowOpen(windows, now)
		if nextOpen != nil {
			status.NextWindow = nextOpen
			status.WindowsUntil = nextOpen.Opens.Sub(now)
		}
	}

	return status
}

// isInWindow checks if the current time is within a window
func (e *WindowEvaluator) isInWindow(w config.UpdateWindow, now time.Time) bool {
	// Get timezone
	loc := e.defaultTimezone
	if w.Timezone != "" {
		if l, err := time.LoadLocation(w.Timezone); err == nil {
			loc = l
		}
	}

	now = now.In(loc)

	// Check day of week
	dayName := strings.ToLower(now.Weekday().String())
	dayMatch := false
	for _, day := range w.Days {
		d := strings.ToLower(strings.TrimSpace(day))
		if d == "*" || d == dayName {
			dayMatch = true
			break
		}
	}

	if !dayMatch {
		return false
	}

	// Check time range
	start := w.Start
	end := w.End

	if start == "" && end == "" {
		return true // All day
	}

	if start == "" {
		start = "00:00"
	}
	if end == "" {
		end = "23:59"
	}

	currentTime := now.Format("15:04")

	// Handle overnight windows (e.g., 22:00 - 04:00)
	if start > end {
		return currentTime >= start || currentTime <= end
	}

	return currentTime >= start && currentTime <= end
}

// findNextWindowOpen finds when the next window opens
func (e *WindowEvaluator) findNextWindowOpen(windows []config.UpdateWindow, now time.Time) *WindowInfo {
	var candidates []WindowInfo

	for _, w := range windows {
		nextOpen := e.calculateNextOpen(w, now)
		if nextOpen != nil {
			candidates = append(candidates, *nextOpen)
		}
	}

	if len(candidates) == 0 {
		return nil
	}

	// Sort by open time
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Opens.Before(candidates[j].Opens)
	})

	return &candidates[0]
}

// calculateNextOpen calculates when a window opens next
func (e *WindowEvaluator) calculateNextOpen(w config.UpdateWindow, now time.Time) *WindowInfo {
	loc := e.defaultTimezone
	if w.Timezone != "" {
		if l, err := time.LoadLocation(w.Timezone); err == nil {
			loc = l
		}
	}

	now = now.In(loc)

	start := w.Start
	if start == "" {
		start = "00:00"
	}

	startTime, err := time.Parse("15:04", start)
	if err != nil {
		return nil
	}

	// Check next 7 days
	for i := 0; i < 7; i++ {
		checkDate := now.AddDate(0, 0, i)
		dayName := strings.ToLower(checkDate.Weekday().String())

		// Check if this day is in the window
		dayMatch := false
		for _, day := range w.Days {
			d := strings.ToLower(strings.TrimSpace(day))
			if d == "*" || d == dayName {
				dayMatch = true
				break
			}
		}

		if dayMatch {
			windowOpen := time.Date(
				checkDate.Year(), checkDate.Month(), checkDate.Day(),
				startTime.Hour(), startTime.Minute(), 0, 0, loc,
			)

			// Skip if in the past
			if windowOpen.After(now) {
				info := e.windowToInfo(w, windowOpen)
				info.Opens = windowOpen

				// Calculate closes time
				end := w.End
				if end == "" {
					end = "23:59"
				}
				if endTime, err := time.Parse("15:04", end); err == nil {
					info.Closes = time.Date(
						checkDate.Year(), checkDate.Month(), checkDate.Day(),
						endTime.Hour(), endTime.Minute(), 0, 0, loc,
					)
					// Handle overnight
					if info.Closes.Before(info.Opens) {
						info.Closes = info.Closes.AddDate(0, 0, 1)
					}
				}

				return info
			}
		}
	}

	return nil
}

// windowToInfo converts a window config to WindowInfo
func (e *WindowEvaluator) windowToInfo(w config.UpdateWindow, now time.Time) *WindowInfo {
	return &WindowInfo{
		Days:     w.Days,
		Start:    w.Start,
		End:      w.End,
		Timezone: w.Timezone,
	}
}

// FormatNextWindow formats the next window time for display
func FormatNextWindow(next *WindowInfo) string {
	if next == nil {
		return "No upcoming windows"
	}

	if next.Opens.IsZero() {
		return "Unknown"
	}

	now := time.Now()
	until := next.Opens.Sub(now)

	if until < time.Hour {
		return next.Opens.Format("15:04")
	} else if until < 24*time.Hour {
		return next.Opens.Format("Today at 15:04")
	} else if until < 48*time.Hour {
		return next.Opens.Format("Tomorrow at 15:04")
	}

	return next.Opens.Format("Monday at 15:04")
}

// IsValidWindowConfig validates window configuration
func IsValidWindowConfig(w config.UpdateWindow) error {
	// Validate days
	if len(w.Days) == 0 {
		return nil // No days means all days
	}

	validDays := map[string]bool{
		"monday": true, "tuesday": true, "wednesday": true,
		"thursday": true, "friday": true, "saturday": true, "sunday": true,
		"mon": true, "tue": true, "wed": true, "thu": true, "fri": true, "sat": true, "sun": true,
		"*": true,
	}

	for _, day := range w.Days {
		d := strings.ToLower(strings.TrimSpace(day))
		if !validDays[d] {
			return &WindowValidationError{
				Field:   "days",
				Value:   day,
				Message: "invalid day name",
			}
		}
	}

	// Validate times
	if w.Start != "" {
		if _, err := time.Parse("15:04", w.Start); err != nil {
			return &WindowValidationError{
				Field:   "start",
				Value:   w.Start,
				Message: "invalid time format, use HH:MM",
			}
		}
	}

	if w.End != "" {
		if _, err := time.Parse("15:04", w.End); err != nil {
			return &WindowValidationError{
				Field:   "end",
				Value:   w.End,
				Message: "invalid time format, use HH:MM",
			}
		}
	}

	// Validate timezone
	if w.Timezone != "" {
		if _, err := time.LoadLocation(w.Timezone); err != nil {
			return &WindowValidationError{
				Field:   "timezone",
				Value:   w.Timezone,
				Message: "invalid timezone",
			}
		}
	}

	return nil
}

// WindowValidationError represents a window validation error
type WindowValidationError struct {
	Field   string
	Value   string
	Message string
}

func (e *WindowValidationError) Error() string {
	return e.Field + ": " + e.Message + " (got: " + e.Value + ")"
}
