package server

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"flowspec/web"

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

			origin := r.Header.Get("Origin")
			if r.Host != host || (origin != "" || r.Method != "GET") && origin != "http://"+host {
				return echo.ErrForbidden
			}

			if strings.HasPrefix(c.Path(), "/api/") {
				if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-FlowSpec-Token")), []byte(token)) != 1 {
					return echo.ErrUnauthorized
				}

				r.Body = http.MaxBytesReader(c.Response(), r.Body, 2<<20)
			}

			return next(c)
		}
	}
}

func decode(c echo.Context, input any) error {
	d := json.NewDecoder(c.Request().Body)
	d.DisallowUnknownFields()

	if err := d.Decode(input); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return echo.ErrStatusRequestEntityTooLarge
		}

		return echo.NewHTTPError(422, "JSON inválido")
	}

	if d.Decode(new(any)) != io.EOF {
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

func assets(e *echo.Echo) {
	for path, file := range map[string]string{"/": "index.html", "/app.js": "dist/app.js", "/app.css": "dist/app.css"} {
		e.GET(path, func(c echo.Context) error {
			data, err := web.Assets.ReadFile(file)
			if err != nil {
				return err
			}

			switch path {
			case "/":
				return c.HTMLBlob(200, data)
			case "/app.js":
				return c.Blob(200, "application/javascript", data)
			default:
				return c.Blob(200, "text/css", data)
			}
		})
	}
}
