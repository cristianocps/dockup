// Package scheduler provides update scheduling and cron-like functionality.
package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/models"
)

// Scheduler manages scheduled tasks and update windows
type Scheduler struct {
	cron *cron.Cron
	log  *logrus.Logger
	mu   sync.RWMutex

	// Registered tasks
	tasks map[string]*ScheduledTask

	// Callbacks
	onWindowOpen  func(window *WindowEvent)
	onWindowClose func(window *WindowEvent)
}

// ScheduledTask represents a scheduled task
type ScheduledTask struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Schedule    string       `json:"schedule"` // Cron expression
	Enabled     bool         `json:"enabled"`
	LastRun     time.Time    `json:"last_run"`
	NextRun     time.Time    `json:"next_run"`
	RunCount    int          `json:"run_count"`
	EntryID     cron.EntryID `json:"-"`
	Handler     func()       `json:"-"`
}

// WindowEvent represents an update window event
type WindowEvent struct {
	Container   *models.Container
	WindowStart time.Time
	WindowEnd   time.Time
	Timezone    string
}

// NewScheduler creates a new scheduler
func NewScheduler(log *logrus.Logger) *Scheduler {
	return &Scheduler{
		cron:  cron.New(cron.WithSeconds()),
		log:   log,
		tasks: make(map[string]*ScheduledTask),
	}
}

// Start starts the scheduler
func (s *Scheduler) Start() {
	s.log.Info("Starting scheduler")
	s.cron.Start()
}

// Stop stops the scheduler
func (s *Scheduler) Stop() context.Context {
	s.log.Info("Stopping scheduler")
	return s.cron.Stop()
}

// AddTask adds a scheduled task
func (s *Scheduler) AddTask(id, name, schedule string, handler func()) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Create wrapper to track runs
	wrapper := func() {
		s.mu.Lock()
		if task, ok := s.tasks[id]; ok {
			task.LastRun = time.Now()
			task.RunCount++
		}
		s.mu.Unlock()

		handler()
	}

	entryID, err := s.cron.AddFunc(schedule, wrapper)
	if err != nil {
		return err
	}

	s.tasks[id] = &ScheduledTask{
		ID:       id,
		Name:     name,
		Schedule: schedule,
		Enabled:  true,
		EntryID:  entryID,
		Handler:  handler,
	}

	// Update next run time
	s.updateNextRun(id)

	s.log.WithFields(logrus.Fields{
		"task":     name,
		"schedule": schedule,
	}).Info("Task scheduled")

	return nil
}

// RemoveTask removes a scheduled task
func (s *Scheduler) RemoveTask(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task, ok := s.tasks[id]; ok {
		s.cron.Remove(task.EntryID)
		delete(s.tasks, id)
		s.log.WithField("task", task.Name).Info("Task removed")
	}
}

// EnableTask enables a task
func (s *Scheduler) EnableTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[id]
	if !ok {
		return nil
	}

	if task.Enabled {
		return nil
	}

	entryID, err := s.cron.AddFunc(task.Schedule, func() {
		s.mu.Lock()
		task.LastRun = time.Now()
		task.RunCount++
		s.mu.Unlock()
		task.Handler()
	})
	if err != nil {
		return err
	}

	task.EntryID = entryID
	task.Enabled = true
	s.updateNextRun(id)

	return nil
}

// DisableTask disables a task
func (s *Scheduler) DisableTask(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task, ok := s.tasks[id]; ok && task.Enabled {
		s.cron.Remove(task.EntryID)
		task.Enabled = false
	}
}

// GetTask returns a task by ID
func (s *Scheduler) GetTask(id string) *ScheduledTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tasks[id]
}

// ListTasks returns all tasks
func (s *Scheduler) ListTasks() []*ScheduledTask {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*ScheduledTask, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

// updateNextRun updates the next run time for a task
func (s *Scheduler) updateNextRun(id string) {
	task, ok := s.tasks[id]
	if !ok || !task.Enabled {
		return
	}

	entry := s.cron.Entry(task.EntryID)
	task.NextRun = entry.Next
}

// SetOnWindowOpen sets the callback for window open events
func (s *Scheduler) SetOnWindowOpen(fn func(*WindowEvent)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onWindowOpen = fn
}

// SetOnWindowClose sets the callback for window close events
func (s *Scheduler) SetOnWindowClose(fn func(*WindowEvent)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onWindowClose = fn
}

// ScheduleWindowCheck schedules a check for update windows
func (s *Scheduler) ScheduleWindowCheck(checkInterval time.Duration, containers []*models.Container) {
	schedule := fmt.Sprintf("@every %s", checkInterval)
	s.AddTask("window-check", "Update Window Check", schedule, func() {
		now := time.Now()
		for _, container := range containers {
			if container.Config != nil && container.Config.IsInWindow(now) {
				s.mu.RLock()
				callback := s.onWindowOpen
				s.mu.RUnlock()

				if callback != nil {
					callback(&WindowEvent{
						Container:   container,
						WindowStart: now,
					})
				}
			}
		}
	})
}

// RunNow runs a task immediately
func (s *Scheduler) RunNow(id string) error {
	s.mu.RLock()
	task, ok := s.tasks[id]
	s.mu.RUnlock()

	if !ok {
		return fmt.Errorf("task not found: %s", id)
	}

	go task.Handler()
	return nil
}

// GetStats returns scheduler statistics
func (s *Scheduler) GetStats() *SchedulerStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := &SchedulerStats{
		TotalTasks: len(s.tasks),
	}

	for _, task := range s.tasks {
		if task.Enabled {
			stats.EnabledTasks++
		}
		stats.TotalRuns += task.RunCount
	}

	return stats
}

// SchedulerStats contains scheduler statistics
type SchedulerStats struct {
	TotalTasks   int `json:"total_tasks"`
	EnabledTasks int `json:"enabled_tasks"`
	TotalRuns    int `json:"total_runs"`
}
