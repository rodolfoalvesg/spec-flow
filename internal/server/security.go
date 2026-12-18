package server

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

func guard(host, token string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			r := c.Request()
			headers := c.Response().Header()
			headers.Set("Cache-Control", "no-store")
			headers.Set("Referrer-Policy", "no-referrer")
			headers.Set("X-Content-Type-Options", "nosniff")
			headers.Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")

			headers.Set("Cross-Origin-Resource-Policy", "same-origin")
			headers.Set("X-Frame-Options", "DENY")

			if !sameOrigin(r, host) {
				return echo.ErrForbidden
			}

			if strings.HasPrefix(c.Path(), "/api/") {
				if token == "" || len(r.Header.Values("X-FlowSpec-Token")) != 1 || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-FlowSpec-Token")), []byte(token)) != 1 {
					return echo.ErrUnauthorized
				}

				r.Body = http.MaxBytesReader(c.Response(), r.Body, 2<<20)
			}

			return next(c)
		}
	}
}

func sameOrigin(r *http.Request, host string) bool {
	if r.Host != host || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}

	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return r.Method == http.MethodGet
	}

	return len(origins) == 1 && origins[0] == "http://"+host
}

func decode(c echo.Context, input any) error {
	media, _, err := mime.ParseMediaType(c.Request().Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return echo.ErrUnsupportedMediaType
	}

	d := json.NewDecoder(c.Request().Body)
	d.DisallowUnknownFields()

	if err := d.Decode(input); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return echo.ErrStatusRequestEntityTooLarge
		}

		return echo.NewHTTPError(422, "JSON inválido")
	}

	if err := d.Decode(new(any)); err != io.EOF {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return echo.ErrStatusRequestEntityTooLarge
		}

		return echo.NewHTTPError(422, "esperado um documento JSON")
	}

	return nil
}

func handleError(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	status := 500
	detail := "erro interno"
	var problem *echo.HTTPError

	if errors.As(err, &problem) {
		status = problem.Code
		if message, ok := problem.Message.(string); ok {
			detail = message
		}
	}

	c.Response().Header().Set("Content-Type", "application/problem+json")
	_ = c.JSON(status, echo.Map{"type": "about:blank", "status": status, "title": http.StatusText(status), "detail": detail, "code": status})
}

func (a *api) limitWork(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		switch c.Path() {
		case "/api/v1/manifests", "/api/v1/environments", "/api/v1/plans", "/api/v1/runs/:id/events":
			select {
			case a.slots <- struct{}{}:
				defer func() { <-a.slots }()
			default:
				return echo.ErrTooManyRequests
			}
		}

		return next(c)
	}
}
