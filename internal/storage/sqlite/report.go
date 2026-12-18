package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"flowspec/internal/report"
)

var ErrRunning = errors.New("execução ainda em andamento")

func (s *Store) Report(ctx context.Context, id string) (report.Run, error) {
	r, err := s.Progress(ctx, id)
	if err == nil && (r.Status == "RUNNING" || r.Status == "PENDING") {
		return r, ErrRunning
	}

	return r, err
}

func (s *Store) Progress(ctx context.Context, id string) (report.Run, error) {
	var r report.Run
	var plan string

	err := s.db.QueryRowContext(ctx, `SELECT r.id,coalesce(parent_run_id,''),r.status,coalesce(error_code,''),
 engine_version,m.version,started_at,coalesce(finished_at,''),m.sha256,plan_hash,plan_json
 FROM runs r JOIN manifests m ON m.id=r.manifest_id WHERE r.id=?`, id).Scan(
		&r.ID, &r.Parent, &r.Status, &r.Code, &r.Engine, &r.Schema, &r.Started, &r.Finished, &r.ManifestHash, &r.PlanHash, &plan)
	if err != nil {
		return r, err
	}

	var stored struct{ Plan struct{ Steps []report.Node } }
	if err := json.Unmarshal([]byte(plan), &stored); err != nil {
		return r, err
	}

	r.Plan = stored.Plan.Steps

	steps, err := s.steps(ctx, id)
	if err != nil {
		return r, err
	}

	r.Organize(steps)

	return r, nil
}

func (s *Store) steps(ctx context.Context, id string) (map[string]*report.Step, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT s.scenario_id,s.status,coalesce(s.duration_ms,0),
 coalesce(json_extract(s.evidence_json,'$.http_status'),0),a.ordinal,coalesce(a.status,''),
 coalesce(json_extract(a.detail_json,'$.type'),''),coalesce(json_extract(a.detail_json,'$.expected'),''),coalesce(json_extract(a.detail_json,'$.observed'),'')
 FROM scenario_results s LEFT JOIN assertion_results a USING(run_id,scenario_id)
 WHERE s.run_id=? ORDER BY s.scenario_id,a.ordinal`, id)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	steps := map[string]*report.Step{}
	for rows.Next() {
		var step report.Step
		var a report.Assertion
		var ordinal sql.NullInt64

		if err := rows.Scan(&step.ID, &step.Status, &step.Duration, &step.HTTP, &ordinal, &a.Status, &a.Type, &a.Expected, &a.Observed); err != nil {
			return nil, err
		}

		if steps[step.ID] == nil {
			step.Assertions = []report.Assertion{}
			steps[step.ID] = &step
		}

		if ordinal.Valid {
			a.Index = int(ordinal.Int64)
			current := steps[step.ID]
			current.Assertions = append(current.Assertions, a)
		}
	}

	return steps, rows.Err()
}
