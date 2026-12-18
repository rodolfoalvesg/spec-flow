package server

import (
	"context"
	"database/sql"
	"errors"

	"github.com/labstack/echo/v4"
)

type activeRun struct {
	id     string
	cancel context.CancelFunc
}

func (a *api) cancelRun(c echo.Context) error {
	id := c.Param("id")
	status, err := a.store.Status(c.Request().Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		return echo.ErrNotFound
	}

	if err != nil {
		return err
	}

	a.mu.Lock()
	active := a.active
	a.mu.Unlock()

	if status != "RUNNING" || active.id != id || active.cancel == nil {
		return echo.NewHTTPError(409, "execução não está ativa neste servidor")
	}

	active.cancel()

	return c.JSON(202, echo.Map{"run_id": id, "status": "CANCELLING"})
}

func (a *api) owns(id string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.active.id == id
}
