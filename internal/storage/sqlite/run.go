package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"flowspec/internal/runner"
	"flowspec/internal/version"
)

var ErrInactive = errors.New("execução ausente ou encerrada")

type Snapshot struct {
	ID, Seed, Parent                     string
	ManifestHash, Name, Version, Content string
	Environment, Plan                    string
}

func (s *Store) Start(ctx context.Context, r Snapshot) error {
	now := stamp(s.now())
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(r.Plan)))

	return s.write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO manifests(id,name,version,sha256,content,created_at)
 VALUES(?,?,?,?,?,?) ON CONFLICT(sha256) DO NOTHING`, r.ManifestHash, r.Name, r.Version, r.ManifestHash, r.Content, now)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, `INSERT INTO runs(id,manifest_id,environment_snapshot,plan_json,plan_hash,engine_version,seed,status,started_at,parent_run_id,manifest_snapshot)
 SELECT ?,id,?,?,?,?,?,'RUNNING',?,nullif(?,''),nullif(?,content)
 FROM manifests WHERE sha256=?`, r.ID, r.Environment, r.Plan, hash, version.Current, r.Seed, now, r.Parent, r.Content, r.ManifestHash)
		if err != nil {
			return err
		}

		return event(ctx, tx, r.ID, "run.started", now, map[string]string{"status": "RUNNING"})
	})
}

func (s *Store) Finish(ctx context.Context, id string, status runner.Status, code string) error {
	now := stamp(s.now())

	return s.write(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `UPDATE runs SET status=?,finished_at=?,error_code=nullif(?,'')
 WHERE id=? AND status='RUNNING' AND ? IN ('PASSED','FAILED','CANCELLED','ERROR')`, status, now, code, id, status)
		if err != nil {
			return err
		}

		if count, err := result.RowsAffected(); err != nil || count != 1 {
			return ErrInactive
		}

		return event(ctx, tx, id, "run.finished", now, map[string]string{"status": string(status), "error_code": code})
	})
}

func event(ctx context.Context, tx *sql.Tx, id, kind, now string, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `INSERT INTO events(run_id,seq,type,payload_json,created_at)
 SELECT ?,coalesce(max(seq),0)+1,?,?,? FROM events WHERE run_id=?`, id, kind, string(payload), now, id)

	return err
}
