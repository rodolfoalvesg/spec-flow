package server

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"flowspec/internal/storage/sqlite"

	"github.com/labstack/echo/v4"
)

func (a *api) events(c echo.Context) error {
	var cursor int64

	if raw := c.Request().Header.Get("Last-Event-ID"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 0 {
			return echo.ErrBadRequest
		}

		cursor = n
	}

	ctx := c.Request().Context()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	// A separate CLI process can write the same database without signalling this store.
	external := time.NewTicker(time.Second)
	defer external.Stop()

	for {
		changed := a.store.Changes()
		complete, err := a.sendBatch(c, &cursor)
		if err != nil || complete {
			return err
		}

		select {
		case <-ctx.Done():
			return nil
		case <-a.ctx.Done():
			return nil
		case <-changed:
		case <-external.C:
		case <-heartbeat.C:
			if err := sendFrame(c.Response(), ": heartbeat\n\n"); err != nil {
				return err
			}
		}
	}
}

func (a *api) sendBatch(c echo.Context, cursor *int64) (bool, error) {
	for {
		batch, err := a.store.Events(c.Request().Context(), c.Param("id"), *cursor)
		if errors.Is(err, sql.ErrNoRows) {
			return false, echo.ErrNotFound
		}

		if errors.Is(err, sqlite.ErrCursor) {
			return false, echo.ErrBadRequest
		}

		if err != nil {
			return false, err
		}

		if !c.Response().Committed {
			if batch.Complete && len(batch.Events) == 0 {
				return true, c.NoContent(204)
			}

			c.Response().Header().Set("Content-Type", "text/event-stream")
			c.Response().Header().Set("X-Accel-Buffering", "no")

			if err := sendFrame(c.Response(), ": connected\n\n"); err != nil {
				return false, err
			}
		}

		for _, event := range batch.Events {
			frame := fmt.Sprintf("id: %d\nevent: %s\ndata: %s\n\n", event.Seq, event.Type, event.Data)
			if err := sendFrame(c.Response(), frame); err != nil {
				return false, err
			}

			*cursor = event.Seq
		}

		if batch.Complete || len(batch.Events) == 0 {
			return batch.Complete, nil
		}
	}
}

func sendFrame(w *echo.Response, frame string) error {
	control := http.NewResponseController(w.Writer)
	if err := control.SetWriteDeadline(time.Now().Add(30 * time.Second)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}

	if _, err := w.Write([]byte(frame)); err != nil {
		return err
	}

	return control.Flush()
}
