package sqlite

import (
	"context"
	"database/sql"
	"time"
)

type CollectorStatus struct {
	Online        bool       `json:"online"`
	WorkerID      string     `json:"workerId"`
	CurrentURL    string     `json:"currentUrl"`
	Version       string     `json:"version"`
	LastHeartbeat *time.Time `json:"lastHeartbeat,omitempty"`
}

func (s *Store) Heartbeat(ctx context.Context, taskID, workerID, currentURL, version string) error {
	now := time.Now().UTC()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO collector_workers (id, current_url, version, last_heartbeat) VALUES (?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET current_url = excluded.current_url, version = excluded.version, last_heartbeat = excluded.last_heartbeat`, workerID, currentURL, version, now); err != nil {
		return err
	}
	if taskID == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `UPDATE collection_tasks SET worker_id = ?, last_heartbeat = ?, status = CASE WHEN status = 'pending' THEN 'listing' ELSE status END, updated_at = ? WHERE id = ?`, workerID, now, now, taskID)
	return err
}

func (s *Store) CollectorStatus(ctx context.Context) (CollectorStatus, error) {
	var result CollectorStatus
	var heartbeat any
	err := s.db.QueryRowContext(ctx, `SELECT id, current_url, version, last_heartbeat FROM collector_workers ORDER BY last_heartbeat DESC LIMIT 1`).Scan(&result.WorkerID, &result.CurrentURL, &result.Version, &heartbeat)
	if err == sql.ErrNoRows {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	value, err := scanTime(heartbeat)
	if err != nil {
		return result, err
	}
	result.LastHeartbeat = &value
	result.Online = time.Since(value) < 15*time.Second
	return result, nil
}
