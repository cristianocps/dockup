// Package metrics provides Prometheus metrics for observability.
package metrics

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Metrics collects and exposes metrics
type Metrics struct {
	mu sync.RWMutex

	// Container metrics
	containersTotal       int
	containersEnabled     int
	containersAutoUpdate  int
	containersWithUpdates int

	// Update metrics
	updatesTotal      int64
	updatesSuccessful int64
	updatesFailed     int64
	updatesRolledBack int64
	updateDurations   []time.Duration

	// Scan metrics
	scansTotal       int64
	scanDurations    []time.Duration
	lastScanTime     time.Time
	lastScanDuration time.Duration

	// Webhook metrics
	webhooksTotal   int64
	webhooksSuccess int64
	webhooksFailed  int64

	// Queue metrics
	queueSize int
}

// NewMetrics creates a new metrics collector
func NewMetrics() *Metrics {
	return &Metrics{
		updateDurations: make([]time.Duration, 0, 100),
		scanDurations:   make([]time.Duration, 0, 100),
	}
}

// RecordContainers records container counts
func (m *Metrics) RecordContainers(total, enabled, autoUpdate, withUpdates int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.containersTotal = total
	m.containersEnabled = enabled
	m.containersAutoUpdate = autoUpdate
	m.containersWithUpdates = withUpdates
}

// RecordUpdateSuccess records a successful update
func (m *Metrics) RecordUpdateSuccess(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.updatesTotal++
	m.updatesSuccessful++
	m.updateDurations = append(m.updateDurations, duration)

	// Keep only last 100
	if len(m.updateDurations) > 100 {
		m.updateDurations = m.updateDurations[1:]
	}
}

// RecordUpdateFailure records a failed update
func (m *Metrics) RecordUpdateFailure() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.updatesTotal++
	m.updatesFailed++
}

// RecordRollback records a rollback
func (m *Metrics) RecordRollback() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.updatesRolledBack++
}

// RecordScan records a scan operation
func (m *Metrics) RecordScan(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.scansTotal++
	m.lastScanTime = time.Now()
	m.lastScanDuration = duration
	m.scanDurations = append(m.scanDurations, duration)

	if len(m.scanDurations) > 100 {
		m.scanDurations = m.scanDurations[1:]
	}
}

// RecordWebhookSuccess records a successful webhook
func (m *Metrics) RecordWebhookSuccess() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.webhooksTotal++
	m.webhooksSuccess++
}

// RecordWebhookFailure records a failed webhook
func (m *Metrics) RecordWebhookFailure() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.webhooksTotal++
	m.webhooksFailed++
}

// RecordQueueSize records the queue size
func (m *Metrics) RecordQueueSize(size int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.queueSize = size
}

// Handler returns an HTTP handler for Prometheus metrics
func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.mu.RLock()
		defer m.mu.RUnlock()

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")

		// Container metrics
		writeMetric(w, "dockup_containers_total", "Total number of containers", float64(m.containersTotal))
		writeMetric(w, "dockup_containers_enabled", "Number of containers with auto-update enabled", float64(m.containersEnabled))
		writeMetric(w, "dockup_containers_auto_update", "Number of containers in auto-update mode", float64(m.containersAutoUpdate))
		writeMetric(w, "dockup_containers_updates_available", "Number of containers with updates available", float64(m.containersWithUpdates))

		// Update metrics
		writeMetric(w, "dockup_updates_total", "Total number of update attempts", float64(m.updatesTotal))
		writeMetric(w, "dockup_updates_successful_total", "Total number of successful updates", float64(m.updatesSuccessful))
		writeMetric(w, "dockup_updates_failed_total", "Total number of failed updates", float64(m.updatesFailed))
		writeMetric(w, "dockup_updates_rolled_back_total", "Total number of rolled back updates", float64(m.updatesRolledBack))

		// Update duration
		if len(m.updateDurations) > 0 {
			var total time.Duration
			for _, d := range m.updateDurations {
				total += d
			}
			avg := total / time.Duration(len(m.updateDurations))
			writeMetric(w, "dockup_update_duration_seconds_avg", "Average update duration in seconds", avg.Seconds())
		}

		// Scan metrics
		writeMetric(w, "dockup_scans_total", "Total number of scans", float64(m.scansTotal))
		writeMetric(w, "dockup_last_scan_duration_seconds", "Duration of last scan in seconds", m.lastScanDuration.Seconds())
		writeMetric(w, "dockup_last_scan_timestamp", "Timestamp of last scan", float64(m.lastScanTime.Unix()))

		// Webhook metrics
		writeMetric(w, "dockup_webhooks_total", "Total number of webhook attempts", float64(m.webhooksTotal))
		writeMetric(w, "dockup_webhooks_successful_total", "Total number of successful webhooks", float64(m.webhooksSuccess))
		writeMetric(w, "dockup_webhooks_failed_total", "Total number of failed webhooks", float64(m.webhooksFailed))

		// Queue metrics
		writeMetric(w, "dockup_queue_size", "Current size of update queue", float64(m.queueSize))
	})
}

// writeMetric writes a metric in Prometheus format
func writeMetric(w http.ResponseWriter, name, help string, value float64) {
	fmt.Fprintf(w, "# HELP %s %s\n", name, help)
	fmt.Fprintf(w, "# TYPE %s gauge\n", name)
	fmt.Fprintf(w, "%s %g\n", name, value)
}

// GetStats returns current metrics as a struct
func (m *Metrics) GetStats() *MetricsStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return &MetricsStats{
		ContainersTotal:       m.containersTotal,
		ContainersEnabled:     m.containersEnabled,
		ContainersAutoUpdate:  m.containersAutoUpdate,
		ContainersWithUpdates: m.containersWithUpdates,
		UpdatesTotal:          m.updatesTotal,
		UpdatesSuccessful:     m.updatesSuccessful,
		UpdatesFailed:         m.updatesFailed,
		UpdatesRolledBack:     m.updatesRolledBack,
		ScansTotal:            m.scansTotal,
		LastScanTime:          m.lastScanTime,
		WebhooksTotal:         m.webhooksTotal,
		WebhooksSuccess:       m.webhooksSuccess,
		WebhooksFailed:        m.webhooksFailed,
		QueueSize:             m.queueSize,
	}
}

// MetricsStats contains metrics as a struct
type MetricsStats struct {
	ContainersTotal       int       `json:"containers_total"`
	ContainersEnabled     int       `json:"containers_enabled"`
	ContainersAutoUpdate  int       `json:"containers_auto_update"`
	ContainersWithUpdates int       `json:"containers_with_updates"`
	UpdatesTotal          int64     `json:"updates_total"`
	UpdatesSuccessful     int64     `json:"updates_successful"`
	UpdatesFailed         int64     `json:"updates_failed"`
	UpdatesRolledBack     int64     `json:"updates_rolled_back"`
	ScansTotal            int64     `json:"scans_total"`
	LastScanTime          time.Time `json:"last_scan_time"`
	WebhooksTotal         int64     `json:"webhooks_total"`
	WebhooksSuccess       int64     `json:"webhooks_success"`
	WebhooksFailed        int64     `json:"webhooks_failed"`
	QueueSize             int       `json:"queue_size"`
}
