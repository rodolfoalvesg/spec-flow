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

type Recorder func(context.Context, Step, bool) error

type execution struct {
	record    Recorder
	started   Recorder
	origins   map[string]planner.Origin
	isolated  ExecuteIsolated
	executor  engine.Executor
	vars      *variable.Context
	evaluator *assertion.Evaluator
}

func Run(ctx context.Context, m *manifest.Manifest, vars *variable.Context, executor engine.Executor) (Result, error) {
	return RunRecorded(ctx, m, vars, executor, nil)
}

func RunRecorded(ctx context.Context, m *manifest.Manifest, vars *variable.Context, executor engine.Executor, record Recorder) (Result, error) {
	return RunObserved(ctx, m, vars, executor, nil, record)
}

func RunObserved(ctx context.Context, m *manifest.Manifest, vars *variable.Context, executor engine.Executor, started, finished Recorder) (Result, error) {
	plan, err := planner.Build(m, vars)
	if err != nil {
		return Result{Status: Error}, err
	}

	run := execution{executor: executor, vars: vars, record: finished, started: started}

	return run.start(ctx, m, plan)
}

func (run execution) start(ctx context.Context, m *manifest.Manifest, plan []manifest.Scenario) (Result, error) {
	evaluator, err := assertion.Compile(m)
	if err != nil {
		return Result{Status: Error}, err
	}

	run.evaluator = evaluator
	steps, storageErr := run.scenarios(ctx, plan)
	result := Result{Scenarios: steps}

	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()

	for _, s := range m.Cleanup {
		if err := run.notifyStart(cleanup, s, true); err != nil {
			storageErr = err
		}

		step := run.execute(cleanup, s, true)
		result.Cleanup = append(result.Cleanup, step)

		if err := run.save(cleanup, step, true); err != nil {
			storageErr = err
		}
	}

	if storageErr != nil {
		result.Status = Error
		return result, storageErr
	}

	result.summarize(ctx.Err() != nil)

	return result, nil
}

func (run execution) scenarios(ctx context.Context, plan []manifest.Scenario) ([]Step, error) {
	steps := make([]Step, 0, len(plan))
	statuses := map[string]Status{}

	for _, s := range plan {
		current := run
		origin, generated := run.origins[s.ID]
		if generated {
			current.executor = isolatedCase{id: s.ID, rule: origin.Mutation, execute: run.isolated}
		}

		step, err := current.schedule(ctx, s, statuses)
		if err != nil {
			return steps, err
		}

		if generated {
			step.Origin = &origin
		}

		statuses[s.ID] = step.Status
		steps = append(steps, step)

		if err := run.save(ctx, step, false); err != nil {
			return steps, err
		}
	}

	return steps, nil
}

func (run execution) save(ctx context.Context, step Step, cleanup bool) error {
	if run.record == nil {
		return nil
	}

	write, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	return run.record(write, step, cleanup)
}

func (run execution) schedule(ctx context.Context, s manifest.Scenario, statuses map[string]Status) (Step, error) {
	if ctx.Err() != nil {
		return Step{ID: s.ID, Status: Cancelled, Reason: "execução cancelada"}, nil
	}

	for _, id := range s.DependsOn {
		if statuses[id] != Passed {
			return Step{ID: s.ID, Status: Blocked, Reason: "dependência sem sucesso: " + id}, nil
		}
	}

	if err := run.notifyStart(ctx, s, false); err != nil {
		return Step{}, err
	}

	return run.execute(ctx, s, false), nil
}

func (run execution) notifyStart(ctx context.Context, s manifest.Scenario, cleanup bool) error {
	if run.started == nil {
		return nil
	}

	write, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	return run.started(write, Step{ID: s.ID, Status: Running}, cleanup)
}

func (run execution) execute(ctx context.Context, s manifest.Scenario, cleanup bool) Step {
	step := Step{ID: s.ID, Status: Passed}

	if cleanup && ctx.Err() != nil {
		return Step{ID: s.ID, Status: Error, Reason: "prazo esgotado"}
	}

	obs, err := engine.ExecuteStep(ctx, run.executor, run.vars, s, func(resolved manifest.Scenario, obs engine.Observation) error {
		results, err := run.evaluator.Evaluate(resolved, obs, run.vars)
		step.Assertions = results

		return err
	})

	step.Duration = obs.Duration
	step.HTTPStatus = obs.Status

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
