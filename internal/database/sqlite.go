// Package database provides SQLite database implementation.
package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/docker-automation/dockup/internal/models"
)

// SQLiteDB implements the Database interface using SQLite
type SQLiteDB struct {
	db   *sql.DB
	path string
}

// NewSQLiteDB creates a new SQLite database
func NewSQLiteDB(path string) (*SQLiteDB, error) {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	return &SQLiteDB{
		db:   db,
		path: path,
	}, nil
}

// Initialize creates the database schema
func (s *SQLiteDB) Initialize(ctx context.Context) error {
	schema := `
	CREATE TABLE IF NOT EXISTS update_history (
		id TEXT PRIMARY KEY,
		container_id TEXT NOT NULL,
		container_name TEXT NOT NULL,
		host_name TEXT NOT NULL,
		old_image TEXT NOT NULL,
		new_image TEXT NOT NULL,
		old_digest TEXT,
		new_digest TEXT,
		status TEXT NOT NULL,
		version_type TEXT,
		duration INTEGER,
		error TEXT,
		rolled_back INTEGER DEFAULT 0,
		health_passed INTEGER DEFAULT 0,
		started_at DATETIME,
		completed_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_update_history_container ON update_history(container_id);
	CREATE INDEX IF NOT EXISTS idx_update_history_created ON update_history(created_at);

	CREATE TABLE IF NOT EXISTS webhook_logs (
		id TEXT PRIMARY KEY,
		webhook_url TEXT NOT NULL,
		event TEXT NOT NULL,
		payload TEXT,
		status_code INTEGER,
		response TEXT,
		duration INTEGER,
		success INTEGER DEFAULT 0,
		error TEXT,
		attempts INTEGER DEFAULT 1,
		container_id TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_webhook_logs_event ON webhook_logs(event);
	CREATE INDEX IF NOT EXISTS idx_webhook_logs_created ON webhook_logs(created_at);

	CREATE TABLE IF NOT EXISTS container_states (
		container_id TEXT PRIMARY KEY,
		container_name TEXT NOT NULL,
		host_name TEXT NOT NULL,
		image TEXT NOT NULL,
		image_digest TEXT,
		latest_digest TEXT,
		update_available INTEGER DEFAULT 0,
		last_checked DATETIME,
		last_updated DATETIME,
		config TEXT,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS queue_items (
		id TEXT PRIMARY KEY,
		container_id TEXT NOT NULL,
		container_name TEXT NOT NULL,
		host_name TEXT NOT NULL,
		image TEXT NOT NULL,
		new_digest TEXT,
		reason TEXT,
		next_window DATETIME,
		attempts INTEGER DEFAULT 0,
		last_attempt DATETIME,
		queued_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS managed_stacks (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		description TEXT,
		compose_file TEXT NOT NULL,
		env_vars TEXT,
		project_dir TEXT,
		status TEXT DEFAULT 'pending',
		version INTEGER DEFAULT 1,
		last_deployed DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_managed_stacks_name ON managed_stacks(name);
	`

	_, err := s.db.ExecContext(ctx, schema)
	if err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	return nil
}

// Close closes the database connection
func (s *SQLiteDB) Close() error {
	return s.db.Close()
}

// SaveUpdateHistory saves an update history record
func (s *SQLiteDB) SaveUpdateHistory(ctx context.Context, h *UpdateHistory) error {
	query := `
		INSERT INTO update_history (
			id, container_id, container_name, host_name, old_image, new_image,
			old_digest, new_digest, status, version_type, duration, error,
			rolled_back, health_passed, started_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.ExecContext(ctx, query,
		h.ID, h.ContainerID, h.ContainerName, h.HostName, h.OldImage, h.NewImage,
		h.OldDigest, h.NewDigest, h.Status, h.VersionType, int64(h.Duration/time.Millisecond),
		h.Error, h.RolledBack, h.HealthPassed, h.StartedAt, h.CompletedAt,
	)

	return err
}

// GetUpdateHistory retrieves update history with filtering
func (s *SQLiteDB) GetUpdateHistory(ctx context.Context, filter *HistoryFilter) ([]*UpdateHistory, error) {
	query := "SELECT * FROM update_history WHERE 1=1"
	var args []interface{}

	if filter.ContainerID != "" {
		query += " AND container_id = ?"
		args = append(args, filter.ContainerID)
	}
	if filter.ContainerName != "" {
		query += " AND container_name LIKE ?"
		args = append(args, "%"+filter.ContainerName+"%")
	}
	if filter.HostName != "" {
		query += " AND host_name = ?"
		args = append(args, filter.HostName)
	}
	if filter.Status != "" {
		query += " AND status = ?"
		args = append(args, filter.Status)
	}
	if filter.StartDate != nil {
		query += " AND created_at >= ?"
		args = append(args, filter.StartDate)
	}
	if filter.EndDate != nil {
		query += " AND created_at <= ?"
		args = append(args, filter.EndDate)
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
	}
	if filter.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, filter.Offset)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.scanUpdateHistory(rows)
}

// GetUpdateHistoryByContainer retrieves update history for a specific container
func (s *SQLiteDB) GetUpdateHistoryByContainer(ctx context.Context, containerID string, limit int) ([]*UpdateHistory, error) {
	return s.GetUpdateHistory(ctx, &HistoryFilter{
		ContainerID: containerID,
		Limit:       limit,
	})
}

// scanUpdateHistory scans rows into UpdateHistory slice
func (s *SQLiteDB) scanUpdateHistory(rows *sql.Rows) ([]*UpdateHistory, error) {
	var history []*UpdateHistory

	for rows.Next() {
		h := &UpdateHistory{}
		var duration int64
		var rolledBack, healthPassed int

		err := rows.Scan(
			&h.ID, &h.ContainerID, &h.ContainerName, &h.HostName,
			&h.OldImage, &h.NewImage, &h.OldDigest, &h.NewDigest,
			&h.Status, &h.VersionType, &duration, &h.Error,
			&rolledBack, &healthPassed, &h.StartedAt, &h.CompletedAt, &h.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		h.Duration = time.Duration(duration) * time.Millisecond
		h.RolledBack = rolledBack == 1
		h.HealthPassed = healthPassed == 1

		history = append(history, h)
	}

	return history, nil
}

// SaveWebhookLog saves a webhook log entry
func (s *SQLiteDB) SaveWebhookLog(ctx context.Context, l *WebhookLog) error {
	query := `
		INSERT INTO webhook_logs (
			id, webhook_url, event, payload, status_code, response,
			duration, success, error, attempts, container_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.ExecContext(ctx, query,
		l.ID, l.WebhookURL, l.Event, l.Payload, l.StatusCode, l.Response,
		int64(l.Duration/time.Millisecond), l.Success, l.Error, l.Attempts, l.ContainerID,
	)

	return err
}

// GetWebhookLogs retrieves webhook logs with filtering
func (s *SQLiteDB) GetWebhookLogs(ctx context.Context, filter *WebhookLogFilter) ([]*WebhookLog, error) {
	query := "SELECT * FROM webhook_logs WHERE 1=1"
	var args []interface{}

	if filter.WebhookURL != "" {
		query += " AND webhook_url = ?"
		args = append(args, filter.WebhookURL)
	}
	if filter.Event != "" {
		query += " AND event = ?"
		args = append(args, filter.Event)
	}
	if filter.Success != nil {
		query += " AND success = ?"
		if *filter.Success {
			args = append(args, 1)
		} else {
			args = append(args, 0)
		}
	}
	if filter.ContainerID != "" {
		query += " AND container_id = ?"
		args = append(args, filter.ContainerID)
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*WebhookLog
	for rows.Next() {
		l := &WebhookLog{}
		var duration int64
		var success int

		err := rows.Scan(
			&l.ID, &l.WebhookURL, &l.Event, &l.Payload, &l.StatusCode, &l.Response,
			&duration, &success, &l.Error, &l.Attempts, &l.ContainerID, &l.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		l.Duration = time.Duration(duration) * time.Millisecond
		l.Success = success == 1

		logs = append(logs, l)
	}

	return logs, nil
}

// SaveContainerState saves container state
func (s *SQLiteDB) SaveContainerState(ctx context.Context, state *ContainerState) error {
	var configJSON []byte
	if state.Config != nil {
		var err error
		configJSON, err = json.Marshal(state.Config)
		if err != nil {
			return err
		}
	}

	query := `
		INSERT OR REPLACE INTO container_states (
			container_id, container_name, host_name, image, image_digest,
			latest_digest, update_available, last_checked, last_updated, config, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.ExecContext(ctx, query,
		state.ContainerID, state.ContainerName, state.HostName, state.Image,
		state.ImageDigest, state.LatestDigest, state.UpdateAvailable,
		state.LastChecked, state.LastUpdated, string(configJSON), time.Now(),
	)

	return err
}

// GetContainerState retrieves container state
func (s *SQLiteDB) GetContainerState(ctx context.Context, containerID string) (*ContainerState, error) {
	query := "SELECT * FROM container_states WHERE container_id = ?"

	row := s.db.QueryRowContext(ctx, query, containerID)

	state := &ContainerState{}
	var configJSON string
	var updateAvailable int

	err := row.Scan(
		&state.ContainerID, &state.ContainerName, &state.HostName, &state.Image,
		&state.ImageDigest, &state.LatestDigest, &updateAvailable,
		&state.LastChecked, &state.LastUpdated, &configJSON, &state.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	state.UpdateAvailable = updateAvailable == 1

	if configJSON != "" {
		state.Config = &models.ImageManifest{}
		json.Unmarshal([]byte(configJSON), state.Config)
	}

	return state, nil
}

// ListContainerStates lists all container states
func (s *SQLiteDB) ListContainerStates(ctx context.Context) ([]*ContainerState, error) {
	query := "SELECT * FROM container_states ORDER BY container_name"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []*ContainerState
	for rows.Next() {
		state := &ContainerState{}
		var configJSON string
		var updateAvailable int

		err := rows.Scan(
			&state.ContainerID, &state.ContainerName, &state.HostName, &state.Image,
			&state.ImageDigest, &state.LatestDigest, &updateAvailable,
			&state.LastChecked, &state.LastUpdated, &configJSON, &state.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		state.UpdateAvailable = updateAvailable == 1

		if configJSON != "" {
			state.Config = &models.ImageManifest{}
			json.Unmarshal([]byte(configJSON), state.Config)
		}

		states = append(states, state)
	}

	return states, nil
}

// SaveQueueItem saves a queue item
func (s *SQLiteDB) SaveQueueItem(ctx context.Context, item *QueueItemRecord) error {
	query := `
		INSERT OR REPLACE INTO queue_items (
			id, container_id, container_name, host_name, image, new_digest,
			reason, next_window, attempts, last_attempt, queued_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.ExecContext(ctx, query,
		item.ID, item.ContainerID, item.ContainerName, item.HostName, item.Image,
		item.NewDigest, item.Reason, item.NextWindow, item.Attempts, item.LastAttempt, item.QueuedAt,
	)

	return err
}

// GetQueueItems retrieves all queue items
func (s *SQLiteDB) GetQueueItems(ctx context.Context) ([]*QueueItemRecord, error) {
	query := "SELECT * FROM queue_items ORDER BY queued_at"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*QueueItemRecord
	for rows.Next() {
		item := &QueueItemRecord{}
		err := rows.Scan(
			&item.ID, &item.ContainerID, &item.ContainerName, &item.HostName,
			&item.Image, &item.NewDigest, &item.Reason, &item.NextWindow,
			&item.Attempts, &item.LastAttempt, &item.QueuedAt,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

// DeleteQueueItem deletes a queue item
func (s *SQLiteDB) DeleteQueueItem(ctx context.Context, id string) error {
	query := "DELETE FROM queue_items WHERE id = ?"
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}

// GetStats returns database statistics
func (s *SQLiteDB) GetStats(ctx context.Context) (*Stats, error) {
	stats := &Stats{}

	// Update history stats
	row := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM update_history")
	row.Scan(&stats.TotalUpdates)

	row = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM update_history WHERE status = 'success'")
	row.Scan(&stats.SuccessfulUpdates)

	row = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM update_history WHERE status = 'failed'")
	row.Scan(&stats.FailedUpdates)

	row = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM update_history WHERE rolled_back = 1")
	row.Scan(&stats.RolledBackUpdates)

	// Webhook stats
	row = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM webhook_logs")
	row.Scan(&stats.WebhooksTotal)

	row = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM webhook_logs WHERE success = 1")
	row.Scan(&stats.WebhooksSuccess)

	row = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM webhook_logs WHERE success = 0")
	row.Scan(&stats.WebhooksFailed)

	// Queue stats
	row = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM queue_items")
	row.Scan(&stats.QueuedItems)

	return stats, nil
}

// SaveStack saves a new managed stack
func (s *SQLiteDB) SaveStack(ctx context.Context, stack *ManagedStack) error {
	envVarsJSON, err := json.Marshal(stack.EnvVars)
	if err != nil {
		return fmt.Errorf("failed to marshal env vars: %w", err)
	}

	query := `
		INSERT INTO managed_stacks (
			id, name, description, compose_file, env_vars, project_dir,
			status, version, last_deployed, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()
	_, err = s.db.ExecContext(ctx, query,
		stack.ID, stack.Name, stack.Description, stack.ComposeFile, string(envVarsJSON),
		stack.ProjectDir, stack.Status, stack.Version, stack.LastDeployed, now, now,
	)

	return err
}

// GetStack retrieves a stack by ID
func (s *SQLiteDB) GetStack(ctx context.Context, id string) (*ManagedStack, error) {
	query := `
		SELECT id, name, description, compose_file, env_vars, project_dir,
			status, version, last_deployed, created_at, updated_at
		FROM managed_stacks WHERE id = ?
	`

	row := s.db.QueryRowContext(ctx, query, id)
	return s.scanStack(row)
}

// GetStackByName retrieves a stack by name
func (s *SQLiteDB) GetStackByName(ctx context.Context, name string) (*ManagedStack, error) {
	query := `
		SELECT id, name, description, compose_file, env_vars, project_dir,
			status, version, last_deployed, created_at, updated_at
		FROM managed_stacks WHERE name = ?
	`

	row := s.db.QueryRowContext(ctx, query, name)
	return s.scanStack(row)
}

// ListStacks retrieves all managed stacks
func (s *SQLiteDB) ListStacks(ctx context.Context) ([]*ManagedStack, error) {
	query := `
		SELECT id, name, description, compose_file, env_vars, project_dir,
			status, version, last_deployed, created_at, updated_at
		FROM managed_stacks ORDER BY name
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stacks []*ManagedStack
	for rows.Next() {
		stack, err := s.scanStackFromRows(rows)
		if err != nil {
			return nil, err
		}
		stacks = append(stacks, stack)
	}

	return stacks, rows.Err()
}

// UpdateStack updates an existing stack
func (s *SQLiteDB) UpdateStack(ctx context.Context, stack *ManagedStack) error {
	envVarsJSON, err := json.Marshal(stack.EnvVars)
	if err != nil {
		return fmt.Errorf("failed to marshal env vars: %w", err)
	}

	query := `
		UPDATE managed_stacks SET
			name = ?, description = ?, compose_file = ?, env_vars = ?,
			project_dir = ?, status = ?, version = ?, last_deployed = ?, updated_at = ?
		WHERE id = ?
	`

	_, err = s.db.ExecContext(ctx, query,
		stack.Name, stack.Description, stack.ComposeFile, string(envVarsJSON),
		stack.ProjectDir, stack.Status, stack.Version, stack.LastDeployed, time.Now(), stack.ID,
	)

	return err
}

// DeleteStack deletes a stack by ID
func (s *SQLiteDB) DeleteStack(ctx context.Context, id string) error {
	query := "DELETE FROM managed_stacks WHERE id = ?"
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}

// scanStack scans a single row into a ManagedStack
func (s *SQLiteDB) scanStack(row *sql.Row) (*ManagedStack, error) {
	var stack ManagedStack
	var envVarsJSON string
	var lastDeployed sql.NullTime

	err := row.Scan(
		&stack.ID, &stack.Name, &stack.Description, &stack.ComposeFile, &envVarsJSON,
		&stack.ProjectDir, &stack.Status, &stack.Version, &lastDeployed,
		&stack.CreatedAt, &stack.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if lastDeployed.Valid {
		stack.LastDeployed = &lastDeployed.Time
	}

	if envVarsJSON != "" {
		if err := json.Unmarshal([]byte(envVarsJSON), &stack.EnvVars); err != nil {
			return nil, fmt.Errorf("failed to unmarshal env vars: %w", err)
		}
	}

	return &stack, nil
}

// scanStackFromRows scans a row from sql.Rows into a ManagedStack
func (s *SQLiteDB) scanStackFromRows(rows *sql.Rows) (*ManagedStack, error) {
	var stack ManagedStack
	var envVarsJSON string
	var lastDeployed sql.NullTime

	err := rows.Scan(
		&stack.ID, &stack.Name, &stack.Description, &stack.ComposeFile, &envVarsJSON,
		&stack.ProjectDir, &stack.Status, &stack.Version, &lastDeployed,
		&stack.CreatedAt, &stack.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if lastDeployed.Valid {
		stack.LastDeployed = &lastDeployed.Time
	}

	if envVarsJSON != "" {
		if err := json.Unmarshal([]byte(envVarsJSON), &stack.EnvVars); err != nil {
			return nil, fmt.Errorf("failed to unmarshal env vars: %w", err)
		}
	}

	return &stack, nil
}
