package runner

import (
	"context"
	"errors"

	"flowspec/internal/engine"
	"flowspec/internal/manifest"
	"flowspec/internal/patterns"
	"flowspec/internal/planner"
	"flowspec/internal/variable"
)

var ErrExpansionDenied = errors.New("expansão exige autorização, ambiente descartável e isolamento por caso")

// ExecuteIsolated must provision and discard an independent fixture for each case.
type ExecuteIsolated func(ctx context.Context, caseID string, request engine.ResolvedRequest) (engine.Observation, error)

type ExpansionOptions struct {
	Enabled         bool
	Disposable      bool
	ExecuteIsolated ExecuteIsolated
}

func RunExpanded(ctx context.Context, m *manifest.Manifest, vars *variable.Context, executor engine.Executor, options ExpansionOptions) (Result, error) {
	if !options.Enabled || !options.Disposable || options.ExecuteIsolated == nil {
		return Result{Status: Error}, ErrExpansionDenied
	}

	plan, err := planner.Expand(m, vars)
	if err != nil {
		return Result{Status: Error}, err
	}

	run := execution{executor: executor, vars: vars, origins: plan.Origins, isolated: options.ExecuteIsolated}

	return run.start(ctx, m, plan.Scenarios)
}

type isolatedCase struct {
	id      string
	rule    manifest.Rule
	execute ExecuteIsolated
}

func (c isolatedCase) Execute(ctx context.Context, request engine.ResolvedRequest) (engine.Observation, error) {
	body, err := patterns.Mutate(request.Body, c.rule)
	if err != nil {
		return engine.Observation{}, err
	}

	request.Body = body

	return c.execute(ctx, c.id, request)
}
