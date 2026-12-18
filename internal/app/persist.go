package app

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	httpexecutor "flowspec/internal/executor/http"
	"flowspec/internal/runner"
	"flowspec/internal/storage/sqlite"
)

func (p *Prepared) snapshot() (sqlite.Snapshot, error) {
	content, err := p.manifest.Snapshot(p.vars.ContainsSecret, p.Profile.RedactPointers...)
	if err != nil {
		return sqlite.Snapshot{}, err
	}

	preview := p.Summary(false)
	hash := fmt.Sprintf("%x", p.manifest.SHA256)
	plan, err := json.Marshal(map[string]any{"manifest_sha256": hash, "plan": preview})
	if err != nil {
		return sqlite.Snapshot{}, err
	}

	env, err := json.Marshal(SavedEnvironment{
		SourceHash:  fmt.Sprintf("%x", p.manifest.CanonicalHash()),
		Target:      preview.Target,
		Disposable:  p.Profile.Disposable,
		Loopback:    p.Profile.AllowLoopback,
		Private:     p.Profile.AllowPrivate,
		Reusable:    len(p.Profile.Headers) == 0 && len(p.Profile.Allowed) == 0 && p.Profile.BaseURL == preview.Target,
		GeneratorID: p.GeneratorID,
	})
	if err != nil {
		return sqlite.Snapshot{}, err
	}

	name := p.manifest.Name
	if p.vars.ContainsSecret(name) || slices.Contains(p.Profile.RedactPointers, "/name") {
		name = "[REDACTED]"
	}

	return sqlite.Snapshot{
		ID:           p.RunID,
		Parent:       p.Parent,
		Seed:         p.Seed,
		ManifestHash: hash,
		Name:         name,
		Version:      p.manifest.Version,
		Content:      content,
		Plan:         string(plan),
		Environment:  string(env),
	}, nil
}

func (p *Prepared) Begin(ctx context.Context, store *sqlite.Store) error {
	snapshot, err := p.snapshot()
	if err != nil {
		return ErrHistory
	}

	if err := store.Start(ctx, snapshot); err != nil {
		return ErrHistory
	}

	return nil
}

func (p *Prepared) Finish(ctx context.Context, store *sqlite.Store) (runner.Result, error) {
	executor, err := httpexecutor.New(ctx, p.Profile.Target(p.headers))
	if err != nil {
		status := runner.Error
		if ctx.Err() != nil {
			status = runner.Cancelled
		}

		if saveErr := store.Finish(context.WithoutCancel(ctx), p.RunID, status, "TARGET"); saveErr != nil {
			return runner.Result{}, ErrHistory
		}

		return runner.Result{Status: status}, err
	}

	record := func(ctx context.Context, step runner.Step, cleanup bool) error {
		return store.Record(ctx, p.RunID, step, cleanup)
	}

	result, runErr := runner.RunObserved(ctx, p.manifest, p.vars, executor, record, record)

	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	code := ""
	if runErr != nil {
		code = "STORAGE"
		result.Status = runner.Error
	}

	if err := store.Finish(finish, p.RunID, result.Status, code); err != nil {
		return result, ErrHistory
	}

	if err := store.Prune(finish); err != nil || runErr != nil {
		return result, ErrHistory
	}

	return result, nil
}

type SavedEnvironment struct {
	SourceHash  string `json:"source_hash"`
	Target      string `json:"target"`
	Disposable  bool   `json:"disposable"`
	Loopback    bool   `json:"allow_loopback"`
	Private     bool   `json:"allow_private"`
	Reusable    bool   `json:"reusable"`
	GeneratorID string `json:"generator_id"`
}
