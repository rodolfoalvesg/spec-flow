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

	store, err := openHistory(ctx)
	if err != nil {
		return technical, err
	}

	defer store.Close()

	if err := store.Recover(ctx); err != nil {
		return technical, errHistory
	}

	executor, err := httpexecutor.New(ctx, p.profile.Target(p.headers))
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return cancelled, err
		}

		return technical, err
	}

	result, err := p.record(ctx, store, executor)
	if err != nil {
		return technical, err
	}

	if opts.report == "text" {
		err = writeText(w, p.runID, result)
	} else {
		_, err = export(ctx, store, p.runID, opts.report, w)
	}

	if err != nil {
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
