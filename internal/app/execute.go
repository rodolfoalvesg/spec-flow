package app

import (
	"context"

	"flowspec/internal/runner"
	"flowspec/internal/storage/sqlite"
)

func (p *Prepared) Execute(ctx context.Context, store *sqlite.Store) (runner.Result, error) {
	if err := p.Begin(ctx, store); err != nil {
		return runner.Result{}, err
	}

	return p.Finish(ctx, store)
}
