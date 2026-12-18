package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"flowspec/internal/engine"
	"flowspec/internal/runner"
	"flowspec/internal/storage/sqlite"
)

func (p *prepared) snapshot() (sqlite.Snapshot, error) {
	content, err := p.manifest.Snapshot(p.vars.ContainsSecret)
	if err != nil {
		return sqlite.Snapshot{}, err
	}

	preview := p.summary(false)
	hash := fmt.Sprintf("%x", p.manifest.SHA256)
	plan, err := json.Marshal(map[string]any{"manifest_sha256": hash, "plan": preview})
	if err != nil {
		return sqlite.Snapshot{}, err
	}

	env, err := json.Marshal(savedEnvironment{
		SourceHash:  fmt.Sprintf("%x", p.manifest.CanonicalHash()),
		Target:      preview.Target,
		Disposable:  p.profile.Disposable,
		Loopback:    p.profile.AllowLoopback,
		Private:     p.profile.AllowPrivate,
		Reusable:    len(p.profile.Headers) == 0 && len(p.profile.Allowed) == 0 && p.profile.BaseURL == preview.Target,
		GeneratorID: p.generatorID,
	})
	if err != nil {
		return sqlite.Snapshot{}, err
	}

	name := p.manifest.Name
	if p.vars.ContainsSecret(name) {
		name = "[REDACTED]"
	}

	return sqlite.Snapshot{
		ID:           p.runID,
		Parent:       p.parent,
		Seed:         p.seed,
		ManifestHash: hash,
		Name:         name,
		Version:      p.manifest.Version,
		Content:      content,
		Plan:         string(plan),
		Environment:  string(env),
	}, nil
}

func (p *prepared) record(ctx context.Context, store *sqlite.Store, executor engine.Executor) (runner.Result, error) {
	snapshot, err := p.snapshot()
	if err != nil {
		return runner.Result{}, errHistory
	}

	if err := store.Start(ctx, snapshot); err != nil {
		return runner.Result{}, errHistory
	}

	result, runErr := runner.RunRecorded(ctx, p.manifest, p.vars, executor, func(ctx context.Context, step runner.Step, cleanup bool) error {
		return store.Record(ctx, p.runID, step, cleanup)
	})

	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	code := ""
	if runErr != nil {
		code = "STORAGE"
		result.Status = runner.Error
	}

	if err := store.Finish(finish, p.runID, result.Status, code); err != nil {
		return result, errHistory
	}

	if err := store.Prune(finish); err != nil || runErr != nil {
		return result, errHistory
	}

	return result, nil
}
