package server

import (
	"crypto/rand"
	"fmt"
	"slices"
	"strings"

	"flowspec/internal/app"
	"flowspec/internal/environment"
	"flowspec/internal/manifest"
	"flowspec/internal/security"
	"maps"

	"github.com/labstack/echo/v4"
)

type document struct {
	YAML string `json:"yaml"`
}

func readDocument(c echo.Context) (string, error) {
	var input document
	if err := decode(c, &input); err != nil {
		return "", err
	}

	if len(input.YAML) > manifest.MaxBytes {
		return "", echo.NewHTTPError(413, "limite de 1 MiB")
	}

	return input.YAML, nil
}

func (a *api) importManifest(c echo.Context) error {
	raw, err := readDocument(c)
	if err != nil {
		return err
	}

	m, err := manifest.Parse(strings.NewReader(raw))
	if err != nil {
		return echo.NewHTTPError(422, err.Error())
	}

	id := fmt.Sprintf("%x", m.SHA256)
	a.mu.Lock()
	if a.manifests[id] == nil {
		if len(a.recent) == 32 {
			delete(a.manifests, a.recent[0])
			a.recent = a.recent[1:]
		}

		a.recent = append(a.recent, id)
	}

	a.manifests[id] = m
	a.mu.Unlock()

	return c.JSON(201, echo.Map{"id": id, "hash": id})
}

func (a *api) manifest(c echo.Context) error {
	a.mu.Lock()
	m := a.manifests[c.Param("id")]
	profiles := maps.Clone(a.profiles)
	a.mu.Unlock()

	if m == nil {
		return echo.ErrNotFound
	}

	secrets := map[string]string{}
	var pointers []string

	for _, profile := range profiles {
		allowed, err := profile.Secrets()
		if err != nil {
			return err
		}

		maps.Copy(secrets, allowed)
		pointers = append(pointers, profile.RedactPointers...)
	}

	data, err := m.Snapshot(security.Matcher(secrets), pointers...)
	if err != nil {
		return err
	}

	return c.JSONBlob(200, []byte(data))
}

type profileInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Target     string `json:"target"`
	Disposable bool   `json:"disposable"`
}

func info(id string, p environment.Profile) profileInfo {
	return profileInfo{id, p.Name, app.Origin(p.BaseURL), p.Disposable}
}

func (a *api) environments(c echo.Context) error {
	a.mu.Lock()
	items := make([]profileInfo, 0, len(a.profiles))

	for id, p := range a.profiles {
		items = append(items, info(id, p))
	}
	a.mu.Unlock()

	slices.SortFunc(items, func(x, y profileInfo) int { return strings.Compare(x.Name, y.Name) })

	return c.JSON(200, items)
}

func (a *api) importEnvironment(c echo.Context) error {
	raw, err := readDocument(c)
	if err != nil {
		return err
	}

	p, err := environment.Parse(strings.NewReader(raw))
	if err != nil {
		return echo.NewHTTPError(422, "perfil inválido")
	}

	if len(p.Allowed) > 0 {
		return echo.NewHTTPError(422, "Para autorizar segredos, use start --env no terminal.")
	}

	id := rand.Text()
	a.mu.Lock()
	if len(a.profiles) >= 32 {
		a.mu.Unlock()
		return echo.ErrTooManyRequests
	}

	a.profiles[id] = p
	a.mu.Unlock()

	return c.JSON(201, info(id, p))
}
