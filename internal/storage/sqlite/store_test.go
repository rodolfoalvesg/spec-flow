package sqlite

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"flowspec/internal/assertion"
	"flowspec/internal/runner"
)

func openTest(t *testing.T, path string) *Store {
	t.Helper()

	store, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { store.Close() })

	return store
}

func sample(id string) Snapshot {
	return Snapshot{ID: id, ManifestHash: "hash", Name: "users", Version: "1.0", Content: "{}", Plan: "[]", Environment: "{}"}
}

func requireOK(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func TestMigrationAndRecovery(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "history.db")
	s := openTest(t, path)

	info, err := os.Stat(path)
	requireOK(t, err)

	if info.Mode().Perm() != 0600 {
		t.Fatal(info.Mode())
	}

	for pragma, want := range map[string]string{"journal_mode": "wal", "foreign_keys": "1", "busy_timeout": "5000", "user_version": "3"} {
		var got string
		requireOK(t, s.db.QueryRow("PRAGMA "+pragma).Scan(&got))

		if got != want {
			t.Fatalf("%s = %s", pragma, got)
		}
	}

	_, err = s.db.Exec("INSERT INTO scenario_results(run_id,scenario_id,status) VALUES('unknown','a','PASSED')")
	if err == nil {
		t.Fatal("foreign key ignorada")
	}

	requireOK(t, s.Start(ctx, sample("run")))
	requireOK(t, s.Record(ctx, "run", runner.Step{ID: "read", Status: runner.Passed}, false))
	requireOK(t, s.Close())

	s = openTest(t, path)
	requireOK(t, s.Recover(ctx))
	requireOK(t, s.Recover(ctx))

	rows, err := s.List(ctx)
	requireOK(t, err)

	if len(rows) != 1 || rows[0].Status != "ERROR" || rows[0].Code != "INTERRUPTED" {
		t.Fatal(rows)
	}

	if !errors.Is(s.Finish(ctx, "run", runner.Passed, ""), ErrInactive) {
		t.Fatal("reescrita permitida")
	}

	for _, query := range []string{"UPDATE runs SET plan_json='{}'", "UPDATE manifests SET content='x'", "UPDATE scenario_results SET status='ERROR'"} {
		if _, err := s.db.Exec(query); err == nil {
			t.Fatal(query)
		}
	}

	checkCount(t, s, "events", 3)
}

func checkCount(t *testing.T, s *Store, table string, want int) {
	t.Helper()

	var count int
	requireOK(t, s.db.QueryRow("SELECT count(*) FROM "+table).Scan(&count))

	if count != want {
		t.Fatalf("%s: %d, esperado %d", table, count, want)
	}
}

func TestRollback(t *testing.T) {
	ctx := context.Background()
	s := openTest(t, filepath.Join(t.TempDir(), "history.db"))
	requireOK(t, s.Start(ctx, sample("run")))

	invalid := runner.Step{ID: "read", Status: runner.Passed, Assertions: []assertion.Result{{Index: 0}, {Index: 0}}}
	if err := s.Record(ctx, "run", invalid, false); err == nil {
		t.Fatal("ordinal duplicado aceito")
	}

	checkCount(t, s, "scenario_results", 0)
	checkCount(t, s, "assertion_results", 0)
	checkCount(t, s, "events", 1)
}

func TestRetention(t *testing.T) {
	ctx := t.Context()
	s := openTest(t, filepath.Join(t.TempDir(), "history.db"))
	now := time.Now()
	s.now = func() time.Time { return now.Add(-31 * 24 * time.Hour) }

	requireOK(t, s.Start(ctx, sample("active")))
	requireOK(t, s.Start(ctx, sample("old")))
	requireOK(t, s.Record(ctx, "old", runner.Step{ID: "read", Status: runner.Passed}, false))
	requireOK(t, s.Finish(ctx, "old", runner.Passed, ""))

	s.now = time.Now
	requireOK(t, s.Prune(ctx))

	checkCount(t, s, "scenario_results", 0)
	checkCount(t, s, "runs", 1)

	requireOK(t, s.Finish(ctx, "active", runner.Passed, ""))
	requireOK(t, s.Prune(ctx))
	checkCount(t, s, "manifests", 0)

	requireOK(t, s.Start(ctx, sample("latest")))

	_, err := s.db.Exec(`WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<1001)
 INSERT INTO runs(id,manifest_id,environment_snapshot,plan_json,plan_hash,engine_version,seed,status,started_at)
 SELECT 'r'||i,'hash','{}','[]','h','v','','PASSED',? FROM n`, stamp(now))
	requireOK(t, err)
	requireOK(t, s.Prune(ctx))
	checkCount(t, s, "runs", 1000)
}

func TestMigrationRollback(t *testing.T) {
	s := openTest(t, filepath.Join(t.TempDir(), "history.db"))

	_, err := s.db.Exec("DROP TRIGGER manifest_immutable; PRAGMA user_version=1")
	requireOK(t, err)

	if err := s.migrate(t.Context()); err == nil {
		t.Fatal("conflito de migração ignorado")
	}

	var count, version int
	requireOK(t, s.db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name='manifest_immutable'").Scan(&count))
	requireOK(t, s.db.QueryRow("PRAGMA user_version").Scan(&version))

	if count != 0 || version != 1 {
		t.Fatal("migração parcial")
	}

	_, err = s.db.Exec("PRAGMA user_version=99")
	requireOK(t, err)

	if !errors.Is(s.migrate(t.Context()), ErrVersion) {
		t.Fatal("versão futura aceita")
	}
}

func TestEventCursorAfterReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	s := openTest(t, path)
	ctx := t.Context()
	requireOK(t, s.Start(ctx, sample("run")))

	for i := 0; i < 130; i++ {
		requireOK(t, s.Record(ctx, "run", runner.Step{ID: strconv.Itoa(i), Status: runner.Passed}, false))
	}

	requireOK(t, s.Finish(ctx, "run", runner.Passed, ""))
	first, err := s.Events(ctx, "run", 0)
	requireOK(t, err)

	if first.Complete || len(first.Events) != 128 {
		t.Fatal("lote inicial incorreto")
	}

	requireOK(t, s.Close())
	reopened := openTest(t, path)

	last, err := reopened.Events(ctx, "run", first.Events[127].Seq)
	requireOK(t, err)

	if !last.Complete || len(last.Events) != 4 || last.Events[0].Seq != 129 || last.Events[3].Type != "run.finished" {
		t.Fatal(last)
	}
}

func TestSnapshotByPolicy(t *testing.T) {
	ctx := t.Context()
	s := openTest(t, filepath.Join(t.TempDir(), "history.db"))

	first := sample("first")
	first.Content = `{"field":"original"}`
	second := sample("second")
	second.Content = `{"field":"[REDACTED]"}`

	for _, run := range []Snapshot{first, second} {
		requireOK(t, s.Start(ctx, run))
		requireOK(t, s.Finish(ctx, run.ID, runner.Passed, ""))
	}

	for _, run := range []Snapshot{first, second} {
		source, err := s.ReplaySource(ctx, run.ID)
		requireOK(t, err)

		if source.Content != run.Content {
			t.Fatal("snapshot de outra execução")
		}
	}

	if _, err := s.db.Exec("UPDATE runs SET manifest_snapshot=NULL"); err == nil {
		t.Fatal("snapshot alterado")
	}
}
