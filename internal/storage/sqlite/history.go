package sqlite

import (
	"context"
	"database/sql"
	"time"
)

type Entry struct {
	ID      string `json:"id"`
	Started string `json:"started_at"`
	Status  string `json:"status"`
	Code    string `json:"error_code,omitempty"`
}

func (s *Store) List(ctx context.Context) ([]Entry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, started_at, status, coalesce(error_code,'')
 FROM runs ORDER BY started_at DESC,id DESC LIMIT 1000`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []Entry{}

	for rows.Next() {
		var entry Entry
		if err := rows.Scan(&entry.ID, &entry.Started, &entry.Status, &entry.Code); err != nil {
			return nil, err
		}

		items = append(items, entry)
	}

	return items, rows.Err()
}

// Recover must run under the exclusive process lock.
func (s *Store) Recover(ctx context.Context) error {
	return s.write(ctx, func(tx *sql.Tx) error {
		now := stamp(s.now())
		_, err := tx.ExecContext(ctx, `INSERT INTO events(run_id,seq,type,payload_json,created_at)
 SELECT id, (SELECT coalesce(max(seq),0)+1 FROM events WHERE run_id=runs.id),
 'run.finished','{"status":"ERROR","error_code":"INTERRUPTED"}',?
 FROM runs WHERE status='RUNNING'`, now)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, `UPDATE runs SET status='ERROR',error_code='INTERRUPTED',finished_at=? WHERE status='RUNNING'`, now)

		return err
	})
}

func (s *Store) Prune(ctx context.Context) error {
	cutoff := stamp(s.now().Add(-30 * 24 * time.Hour))

	return s.write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM runs WHERE status NOT IN ('PENDING','RUNNING')
 AND (started_at < ? OR id IN (SELECT id FROM runs ORDER BY started_at DESC,id DESC LIMIT -1 OFFSET 1000))`, cutoff)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, `DELETE FROM manifests WHERE NOT EXISTS (SELECT 1 FROM runs WHERE manifest_id=manifests.id)`)

		return err
	})
}
