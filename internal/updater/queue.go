// Package updater provides update queue management for scheduled updates.
package updater

import (
	"context"
	"sync"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/models"
	"github.com/docker-automation/dockup/internal/policy"
)

// Queue manages pending updates that are waiting for their update window
type Queue struct {
	items       map[string]*QueueItem
	mu          sync.RWMutex
	log         *logrus.Logger
	maxAge      time.Duration
	onReady     func(*QueueItem)
}

// QueueItem represents a queued update
type QueueItem struct {
	ID           string              `json:"id"`
	Container    *models.Container   `json:"container"`
	QueuedAt     time.Time           `json:"queued_at"`
	NextWindow   *time.Time          `json:"next_window,omitempty"`
	Attempts     int                 `json:"attempts"`
	LastAttempt  time.Time           `json:"last_attempt,omitempty"`
	Reason       string              `json:"reason"`
	Priority     int                 `json:"priority"`
	NewImage     *models.ImageManifest `json:"new_image"`
}

// NewQueue creates a new update queue
func NewQueue(log *logrus.Logger) *Queue {
	return &Queue{
		items:  make(map[string]*QueueItem),
		log:    log,
		maxAge: 24 * time.Hour, // Items expire after 24 hours
	}
}

// SetOnReady sets the callback for when items become ready
func (q *Queue) SetOnReady(fn func(*QueueItem)) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.onReady = fn
}

// Add adds an update to the queue
func (q *Queue) Add(container *models.Container, reason string, nextWindow *time.Time) {
	q.mu.Lock()
	defer q.mu.Unlock()

	id := container.UniqueID()

	// Check if already in queue
	if existing, ok := q.items[id]; ok {
		// Update existing item
		existing.Container = container
		existing.NextWindow = nextWindow
		existing.Reason = reason
		if container.LatestImage != nil {
			existing.NewImage = container.LatestImage
		}
		q.log.WithField("container", container.Name).Debug("Updated existing queue item")
		return
	}

	// Add new item
	item := &QueueItem{
		ID:         id,
		Container:  container,
		QueuedAt:   time.Now(),
		NextWindow: nextWindow,
		Reason:     reason,
		Priority:   q.calculatePriority(container),
	}

	if container.LatestImage != nil {
		item.NewImage = container.LatestImage
	}

	q.items[id] = item
	q.log.WithFields(logrus.Fields{
		"container":  container.Name,
		"nextWindow": nextWindow,
	}).Info("Added update to queue")
}

// Remove removes an item from the queue
func (q *Queue) Remove(containerID string) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for id, item := range q.items {
		if item.Container.ID == containerID || item.Container.UniqueID() == containerID {
			delete(q.items, id)
			q.log.WithField("container", item.Container.Name).Debug("Removed from queue")
			return
		}
	}
}

// Get retrieves an item from the queue
func (q *Queue) Get(id string) *QueueItem {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.items[id]
}

// List returns all queued items
func (q *Queue) List() []*QueueItem {
	q.mu.RLock()
	defer q.mu.RUnlock()

	items := make([]*QueueItem, 0, len(q.items))
	for _, item := range q.items {
		items = append(items, item)
	}
	return items
}

// GetReady returns items that are ready to be updated (within their window)
func (q *Queue) GetReady(now time.Time) []*QueueItem {
	q.mu.RLock()
	defer q.mu.RUnlock()

	var ready []*QueueItem
	for _, item := range q.items {
		if q.isReady(item, now) {
			ready = append(ready, item)
		}
	}
	return ready
}

// isReady checks if an item is ready to be processed
func (q *Queue) isReady(item *QueueItem, now time.Time) bool {
	// Check if the container's update window is now open
	if item.Container.Config != nil {
		return item.Container.Config.IsInWindow(now)
	}
	return true // No window restriction
}

// ProcessReady processes all ready items
func (q *Queue) ProcessReady(now time.Time) []*QueueItem {
	ready := q.GetReady(now)

	q.mu.Lock()
	defer q.mu.Unlock()

	for _, item := range ready {
		item.LastAttempt = now
		item.Attempts++

		// Call the ready callback
		if q.onReady != nil {
			go q.onReady(item)
		}

		// Remove from queue after processing
		delete(q.items, item.ID)
	}

	return ready
}

// Size returns the number of items in the queue
func (q *Queue) Size() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.items)
}

// Clear removes all items from the queue
func (q *Queue) Clear() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = make(map[string]*QueueItem)
}

// Cleanup removes expired items from the queue
func (q *Queue) Cleanup() int {
	q.mu.Lock()
	defer q.mu.Unlock()

	now := time.Now()
	removed := 0

	for id, item := range q.items {
		if now.Sub(item.QueuedAt) > q.maxAge {
			delete(q.items, id)
			removed++
			q.log.WithField("container", item.Container.Name).Debug("Expired queue item removed")
		}
	}

	return removed
}

// calculatePriority calculates the priority of an update
func (q *Queue) calculatePriority(container *models.Container) int {
	priority := 0

	// Higher priority for auto-update mode
	if container.Config != nil && container.Config.Mode == "auto" {
		priority += 10
	}

	// Higher priority for security updates (if detectable)
	// This would require parsing CVE info from image metadata

	return priority
}

// Stats returns queue statistics
func (q *Queue) Stats() *QueueStats {
	q.mu.RLock()
	defer q.mu.RUnlock()

	stats := &QueueStats{
		TotalItems: len(q.items),
	}

	now := time.Now()
	for _, item := range q.items {
		if q.isReady(item, now) {
			stats.ReadyItems++
		}
		if item.Attempts > 0 {
			stats.RetryItems++
		}
	}

	stats.WaitingItems = stats.TotalItems - stats.ReadyItems

	return stats
}

// QueueStats contains queue statistics
type QueueStats struct {
	TotalItems   int `json:"total_items"`
	ReadyItems   int `json:"ready_items"`
	WaitingItems int `json:"waiting_items"`
	RetryItems   int `json:"retry_items"`
}

// QueueManager manages the update queue with periodic processing
type QueueManager struct {
	queue        *Queue
	updater      *Updater
	policyEngine *policy.Engine
	log          *logrus.Logger
	stopCh       chan struct{}
	wg           sync.WaitGroup
}

// NewQueueManager creates a new queue manager
func NewQueueManager(
	queue *Queue,
	updater *Updater,
	policyEngine *policy.Engine,
	log *logrus.Logger,
) *QueueManager {
	return &QueueManager{
		queue:        queue,
		updater:      updater,
		policyEngine: policyEngine,
		log:          log,
		stopCh:       make(chan struct{}),
	}
}

// Start starts the queue manager
func (qm *QueueManager) Start(ctx context.Context, checkInterval time.Duration) {
	qm.wg.Add(1)
	go func() {
		defer qm.wg.Done()
		ticker := time.NewTicker(checkInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-qm.stopCh:
				return
			case <-ticker.C:
				qm.processQueue()
			}
		}
	}()

	qm.log.Info("Queue manager started")
}

// Stop stops the queue manager
func (qm *QueueManager) Stop() {
	close(qm.stopCh)
	qm.wg.Wait()
	qm.log.Info("Queue manager stopped")
}

// processQueue processes ready queue items
func (qm *QueueManager) processQueue() {
	now := time.Now()
	ready := qm.queue.GetReady(now)

	if len(ready) == 0 {
		return
	}

	qm.log.Infof("Processing %d ready queue items", len(ready))

	for _, item := range ready {
		// Double-check with policy engine
		decision := qm.policyEngine.Evaluate(item.Container, now)
		if !decision.ShouldUpdate {
			qm.log.WithField("container", item.Container.Name).
				Debugf("Skipping queued update: %s", decision.Reason)
			continue
		}

		// Perform the update
		ctx := context.Background()
		result, err := qm.updater.Update(ctx, item.Container)
		if err != nil {
			qm.log.WithField("container", item.Container.Name).
				Errorf("Queued update failed: %v", err)
			continue
		}

		if result.Success {
			qm.log.WithField("container", item.Container.Name).
				Infof("Queued update completed successfully")
			qm.queue.Remove(item.ID)
		}
	}

	// Cleanup expired items
	qm.queue.Cleanup()
}

// GetQueue returns the underlying queue
func (qm *QueueManager) GetQueue() *Queue {
	return qm.queue
}
