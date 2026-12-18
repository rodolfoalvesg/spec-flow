package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"flowspec/schemas"
)

var ErrVersion = errors.New("versão do histórico incompatível")

const immutable = `
CREATE TRIGGER manifest_immutable BEFORE UPDATE ON manifests
BEGIN SELECT RAISE(ABORT,'immutable manifest'); END;

CREATE TRIGGER run_snapshot_immutable BEFORE UPDATE OF
 id,manifest_id,environment_snapshot,plan_json,plan_hash,engine_version,seed,started_at ON runs
BEGIN SELECT RAISE(ABORT,'immutable snapshot'); END;

CREATE TRIGGER run_final BEFORE UPDATE OF status,finished_at,error_code ON runs
WHEN OLD.status NOT IN ('RUNNING','PENDING')
BEGIN SELECT RAISE(ABORT,'finished run'); END;

CREATE TRIGGER scenario_immutable BEFORE UPDATE ON scenario_results
BEGIN SELECT RAISE(ABORT,'immutable scenario'); END;

CREATE TRIGGER assertion_immutable BEFORE UPDATE ON assertion_results
BEGIN SELECT RAISE(ABORT,'immutable assertion'); END;

CREATE TRIGGER event_immutable BEFORE UPDATE ON events
BEGIN SELECT RAISE(ABORT,'immutable event'); END;
`

const perRunSnapshot = `
ALTER TABLE runs ADD COLUMN manifest_snapshot TEXT;
CREATE TRIGGER run_manifest_immutable BEFORE UPDATE OF manifest_snapshot ON runs
BEGIN SELECT RAISE(ABORT,'immutable manifest snapshot'); END;
`

func (s *Store) migrate(ctx context.Context) error {
	migrations := []string{schemas.Storage, immutable, perRunSnapshot}

	return s.write(ctx, func(tx *sql.Tx) error {
		var version int
		if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
			return err
		}

		if version < 0 || version > len(migrations) {
			return ErrVersion
		}

		for ; version < len(migrations); version++ {
			if _, err := tx.ExecContext(ctx, migrations[version]); err != nil {
				return err
			}

			if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version=%d", version+1)); err != nil {
				return err
			}
		}

		return nil
	})
}
