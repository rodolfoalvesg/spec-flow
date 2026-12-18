package server

import (
	"flowspec/web"
	"github.com/labstack/echo/v4"
)

func assets(e *echo.Echo) {
	for path, file := range map[string]string{
		"/":                 "index.html",
		"/app.js":           "dist/app.js",
		"/app.js.LEGAL.txt": "dist/app.js.LEGAL.txt",
		"/app.css":          "dist/app.css",
	} {
		e.GET(path, func(c echo.Context) error {
			data, err := web.Assets.ReadFile(file)
			if err != nil {
				return err
			}

			switch path {
			case "/":
				return c.HTMLBlob(200, data)
			case "/app.js.LEGAL.txt":
				return c.Blob(200, "text/plain", data)
			case "/app.js":
				return c.Blob(200, "application/javascript", data)
			default:
				return c.Blob(200, "text/css", data)
			}
		})
	}
}
