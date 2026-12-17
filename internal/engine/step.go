package engine

import (
	"context"
	"time"

	"flowspec/internal/manifest"
	"flowspec/internal/variable"
)

// Evaluate returns nil only when every assertion passes.
type Evaluate func(manifest.Scenario, Observation) error

func ExecuteStep(ctx context.Context, executor Executor, vars *variable.Context, scenario manifest.Scenario, evaluate Evaluate) (Observation, error) {
	s, err := vars.Resolve(scenario)
	if err != nil {
		return Observation{}, err
	}

	r := s.Request
	obs, err := executor.Execute(ctx, ResolvedRequest{
		Method:  r.Method,
		Path:    r.Path,
		Headers: r.Headers,
		Body:    r.Body,
		Timeout: time.Duration(r.TimeoutMS) * time.Millisecond,
	})
	if err != nil {
		return obs, err
	}

	if err := evaluate(s, obs); err != nil {
		return obs, err
	}

	return obs, vars.Capture(s.Capture, obs.Body)
}
