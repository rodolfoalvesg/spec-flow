package cli

import (
	"context"
	"errors"
	"io"
	"time"

	httpexecutor "flowspec/internal/executor/http"
	"flowspec/internal/runner"
)

func (p *prepared) run(ctx context.Context, opts options, w io.Writer) (int, error) {
	if p.summary(false).Write && !opts.confirm {
		return invalid, errors.New("escrita requer --confirm-write")
	}

	if ctx.Err() != nil {
		return cancelled, ctx.Err()
	}

	release, err := lock()
	if err != nil {
		return technical, err
	}

	defer release()

	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	executor, err := httpexecutor.New(ctx, p.profile.Target(p.headers))
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return cancelled, err
		}

		return technical, err
	}

	result, err := runner.Run(ctx, p.manifest, p.vars, executor)
	if err != nil {
		return invalid, err
	}

	if err := report(w, opts.report, p.runID, result); err != nil {
		return technical, err
	}

	switch result.Status {
	case runner.Passed:
		return success, nil
	case runner.Failed:
		return failed, nil
	case runner.Cancelled:
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return technical, ctx.Err()
		}

		return cancelled, nil
	default:
		return technical, nil
	}
}
