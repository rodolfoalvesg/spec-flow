package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"flowspec/internal/assertion"
	"flowspec/internal/runner"
)

func (s *Store) Record(ctx context.Context, id string, step runner.Step, cleanup bool) error {
	return s.write(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `INSERT INTO scenario_results(run_id,scenario_id,status,duration_ms,evidence_json)
 SELECT id,?,?,?,json_object('cleanup',?,'http_status',?) FROM runs WHERE id=? AND status='RUNNING'`,
			step.ID, step.Status, step.Duration.Milliseconds(), cleanup, step.HTTPStatus, id)
		if err != nil {
			return err
		}

		if count, err := result.RowsAffected(); err != nil || count != 1 {
			return ErrInactive
		}

		for _, a := range step.Assertions {
			if err := recordAssertion(ctx, tx, id, step.ID, a); err != nil {
				return err
			}
		}

		return event(ctx, tx, id, "scenario.finished", stamp(s.now()), map[string]any{"scenario_id": step.ID, "status": step.Status, "cleanup": cleanup})
	})
}

func recordAssertion(ctx context.Context, tx *sql.Tx, id, scenario string, a assertion.Result) error {
	status := runner.Passed

	if errors.Is(a.Err, assertion.ErrMismatch) {
		status = runner.Failed
	} else if a.Err != nil {
		status = runner.Error
	}

	_, err := tx.ExecContext(ctx, `INSERT INTO assertion_results(run_id,scenario_id,ordinal,status,detail_json)
 VALUES(?,?,?,?,json_object('type',?))`, id, scenario, a.Index, status, a.Type)

	return err
}
