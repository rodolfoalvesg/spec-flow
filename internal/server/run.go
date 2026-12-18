package server

import (
	"context"
	"time"

	"flowspec/internal/app"
	"flowspec/internal/runner"

	"github.com/labstack/echo/v4"
)

type runInput struct {
	PlanID  string `json:"plan_id"`
	Confirm bool   `json:"confirm_write"`
}

func (a *api) start(c echo.Context) error {
	var input runInput
	if err := decode(c, &input); err != nil {
		return err
	}

	release, err := app.Lock()
	if err != nil {
		return echo.ErrTooManyRequests
	}

	p, err := a.consume(input)
	if err != nil {
		release()
		return err
	}

	if err := p.Begin(c.Request().Context(), a.store); err != nil {
		release()
		return err
	}

	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Minute)
	a.mu.Lock()
	a.active = activeRun{id: p.RunID, cancel: cancel}
	a.mu.Unlock()

	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		defer release()

		defer func() {
			cancel()

			a.mu.Lock()
			a.active = activeRun{}
			a.mu.Unlock()
		}()

		if _, err := p.Finish(ctx, a.store); err != nil {
			repair, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer stop()

			_ = a.store.Finish(repair, p.RunID, runner.Error, "STORAGE")
		}
	}()

	return c.JSON(202, echo.Map{"run_id": p.RunID})
}

func (a *api) consume(input runInput) (*app.Prepared, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	entry, ok := a.plans[input.PlanID]
	if !ok {
		return nil, echo.ErrNotFound
	}

	if !entry.expires.After(time.Now()) {
		delete(a.plans, input.PlanID)
		return nil, echo.NewHTTPError(409, "plano expirado")
	}

	if entry.prepared.Summary(false).Write && !input.Confirm {
		return nil, echo.NewHTTPError(409, "confirme as operações de escrita")
	}

	delete(a.plans, input.PlanID)

	return entry.prepared, nil
}
