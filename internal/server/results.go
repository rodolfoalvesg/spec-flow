package server

import (
	"bytes"
	"database/sql"
	"errors"
	"strconv"

	"flowspec/internal/report"
	"flowspec/internal/storage/sqlite"

	"github.com/labstack/echo/v4"
)

func (a *api) history(c echo.Context) error {
	limit := 25
	if raw := c.QueryParam("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			return echo.NewHTTPError(422, "limit deve estar entre 1 e 100")
		}

		limit = n
	}

	rows, err := a.store.List(c.Request().Context())
	if err != nil {
		return err
	}

	if cursor := c.QueryParam("cursor"); cursor != "" {
		for len(rows) > 0 && rows[0].ID != cursor {
			rows = rows[1:]
		}

		if len(rows) == 0 {
			return echo.NewHTTPError(422, "cursor inválido")
		}

		rows = rows[1:]
	}

	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[limit-1].ID
	}

	return c.JSON(200, echo.Map{"items": rows, "next_cursor": next})
}

func (a *api) result(c echo.Context) error {
	id := c.Param("id")
	result, err := a.store.Report(c.Request().Context(), id)
	if errors.Is(err, sqlite.ErrRunning) {
		return c.JSON(200, echo.Map{"run_id": id, "status": "RUNNING"})
	}

	if errors.Is(err, sql.ErrNoRows) {
		return echo.ErrNotFound
	}

	if err != nil {
		return err
	}

	counts := map[string]int{}
	for _, step := range result.Scenarios {
		counts[step.Status]++
	}

	return c.JSON(200, struct {
		report.Run
		Counts map[string]int `json:"counts"`
	}{result, counts})
}

func (a *api) report(c echo.Context) error {
	r, err := a.store.Report(c.Request().Context(), c.Param("id"))
	if errors.Is(err, sql.ErrNoRows) {
		return echo.ErrNotFound
	}

	if errors.Is(err, sqlite.ErrRunning) {
		return echo.ErrConflict
	}

	if err != nil {
		return err
	}

	switch c.QueryParam("format") {
	case "", "json":
		return c.JSON(200, r)
	case "junit":
		var buf bytes.Buffer
		if err := report.WriteJUnit(&buf, r); err != nil {
			return err
		}

		return c.Blob(200, "application/xml", buf.Bytes())
	default:
		return echo.NewHTTPError(422, "formato inválido")
	}
}
