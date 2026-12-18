package server

import (
	"crypto/rand"
	"time"

	"flowspec/internal/app"

	"github.com/labstack/echo/v4"
)

func (a *api) prepare(c echo.Context) error {
	var input struct {
		Manifest    string `json:"manifest_id"`
		Environment string `json:"environment_id"`
	}
	if err := decode(c, &input); err != nil {
		return err
	}

	a.mu.Lock()
	m := a.manifests[input.Manifest]
	profile, ok := a.profiles[input.Environment]
	a.mu.Unlock()

	if m == nil || !ok {
		return echo.ErrNotFound
	}

	p := app.New(m)
	p.Profile = profile
	if _, err := p.Compile(); err != nil {
		return echo.NewHTTPError(422, err.Error())
	}

	id := rand.Text()
	now := time.Now()
	expires := now.Add(15 * time.Minute)

	a.mu.Lock()
	for key, entry := range a.plans {
		if !entry.expires.After(now) {
			delete(a.plans, key)
		}
	}

	if len(a.plans) >= 32 {
		a.mu.Unlock()
		return echo.ErrTooManyRequests
	}

	a.plans[id] = plan{p, expires}
	a.mu.Unlock()

	return c.JSON(200, echo.Map{"plan_id": id, "expires_at": expires, "plan": p.Summary(false), "expansion_preview": p.Summary(true)})
}
