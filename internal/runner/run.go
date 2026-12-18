package runner

import (
	"context"
	"errors"
	"time"

	"flowspec/internal/assertion"
	"flowspec/internal/engine"
	"flowspec/internal/manifest"
	"flowspec/internal/planner"
	"flowspec/internal/variable"
)

type execution struct {
	origins   map[string]planner.Origin
	isolated  ExecuteIsolated
	executor  engine.Executor
	vars      *variable.Context
	evaluator *assertion.Evaluator
}

func Run(ctx context.Context, m *manifest.Manifest, vars *variable.Context, executor engine.Executor) (Result, error) {
	plan, err := planner.Build(m, vars)
	if err != nil {
		return Result{Status: Error}, err
	}

	run := execution{executor: executor, vars: vars}

	return run.start(ctx, m, plan)
}

func (run execution) start(ctx context.Context, m *manifest.Manifest, plan []manifest.Scenario) (Result, error) {
	evaluator, err := assertion.Compile(m)
	if err != nil {
		return Result{Status: Error}, err
	}

	run.evaluator = evaluator
	result := Result{Scenarios: run.scenarios(ctx, plan)}

	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()

	for _, s := range m.Cleanup {
		step := run.execute(cleanup, s, true)
		result.Cleanup = append(result.Cleanup, step)
	}

	result.summarize(ctx.Err() != nil)

	return result, nil
}

func (run execution) scenarios(ctx context.Context, plan []manifest.Scenario) []Step {
	steps := make([]Step, 0, len(plan))
	statuses := map[string]Status{}

	for _, s := range plan {
		current := run
		origin, generated := run.origins[s.ID]
		if generated {
			current.executor = isolatedCase{id: s.ID, rule: origin.Mutation, execute: run.isolated}
		}

		step := current.schedule(ctx, s, statuses)
		if generated {
			step.Origin = &origin
		}

		statuses[s.ID] = step.Status
		steps = append(steps, step)
	}

	return steps
}

func (run execution) schedule(ctx context.Context, s manifest.Scenario, statuses map[string]Status) Step {
	if ctx.Err() != nil {
		return Step{ID: s.ID, Status: Cancelled, Reason: "execução cancelada"}
	}

	for _, id := range s.DependsOn {
		if statuses[id] != Passed {
			return Step{ID: s.ID, Status: Blocked, Reason: "dependência sem sucesso: " + id}
		}
	}

	return run.execute(ctx, s, false)
}

func (run execution) execute(ctx context.Context, s manifest.Scenario, cleanup bool) Step {
	step := Step{ID: s.ID, Status: Passed}

	if cleanup && ctx.Err() != nil {
		return Step{ID: s.ID, Status: Error, Reason: "prazo esgotado"}
	}

	_, err := engine.ExecuteStep(ctx, run.executor, run.vars, s, func(resolved manifest.Scenario, obs engine.Observation) error {
		results, err := run.evaluator.Evaluate(resolved, obs, run.vars)
		step.Assertions = results

		return err
	})

	switch {
	case err == nil:
		return step
	case cleanup && errors.Is(err, variable.ErrMissing):
		step.Status, step.Reason = Skipped, "variável indisponível"
	case !cleanup && ctx.Err() != nil && errors.Is(err, ctx.Err()):
		step.Status, step.Reason = Cancelled, "execução cancelada"
	case errors.Is(err, assertion.ErrMismatch):
		step.Status, step.Reason = Failed, err.Error()
	default:
		step.Status, step.Reason = Error, "erro técnico na execução"
	}

	return step
}
