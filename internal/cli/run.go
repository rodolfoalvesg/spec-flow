package cli

import (
	"context"
	"errors"
	"io"
	"time"

	"flowspec/internal/app"
	"flowspec/internal/runner"
)

func runPlan(p *app.Prepared, ctx context.Context, opts options, w io.Writer) (int, error) {
	if p.Summary(false).Write && !opts.confirm {
		return invalid, errors.New("escrita requer --confirm-write")
	}

	if ctx.Err() != nil {
		return cancelled, ctx.Err()
	}

	release, err := app.Lock()
	if err != nil {
		return technical, err
	}

	defer release()

	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	store, err := app.OpenHistory(ctx)
	if err != nil {
		return technical, err
	}

	defer store.Close()

	if err := store.Recover(ctx); err != nil {
		return technical, app.ErrHistory
	}

	result, err := p.Execute(ctx, store)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return cancelled, err
		}
		return technical, err
	}

	if opts.report == "text" {
		err = writeText(w, p.RunID, result)
	} else {
		_, err = export(ctx, store, p.RunID, opts.report, w)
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
