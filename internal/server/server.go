package server

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"flowspec/internal/app"
	"flowspec/internal/environment"
	"flowspec/internal/manifest"
	"flowspec/internal/storage/sqlite"
	"flowspec/internal/version"

	"github.com/labstack/echo/v4"
)

type plan struct {
	prepared *app.Prepared
	expires  time.Time
}

type api struct {
	active    activeRun
	ctx       context.Context
	store     *sqlite.Store
	mu        sync.Mutex
	recent    []string
	manifests map[string]*manifest.Manifest
	profiles  map[string]environment.Profile
	plans     map[string]plan
	workers   sync.WaitGroup
	slots     chan struct{}
}

func newAPI(ctx context.Context, store *sqlite.Store) *api {
	return &api{ctx: ctx, store: store, slots: make(chan struct{}, 10),
		manifests: map[string]*manifest.Manifest{},
		profiles:  map[string]environment.Profile{},
		plans:     map[string]plan{},
	}
}

func (a *api) handler(host, token string) http.Handler {
	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = handleError
	e.Use(guard(host, token), a.limitWork)

	g := e.Group("/api/v1")
	g.GET("/health", func(c echo.Context) error { return c.JSON(200, echo.Map{"version": version.Current, "status": "ok"}) })
	g.POST("/manifests", a.importManifest)
	g.GET("/manifests/:id", a.manifest)
	g.GET("/environments", a.environments)
	g.POST("/environments", a.importEnvironment)
	g.POST("/plans", a.prepare)
	g.POST("/runs", a.start)
	g.GET("/runs", a.history)
	g.GET("/runs/:id", a.result)
	g.GET("/runs/:id/events", a.events)
	g.POST("/runs/:id/cancel", a.cancelRun)
	g.GET("/runs/:id/report", a.report)

	assets(e)

	return e
}

func Start(ctx context.Context, port int, profile *environment.Profile, w io.Writer) error {
	if port < 1 || port > 65535 {
		return errors.New("porta inválida")
	}

	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}

	defer listener.Close()

	store, err := app.OpenHistory(ctx)
	if err != nil {
		return err
	}

	defer store.Close()

	if release, err := app.Lock(); err == nil {
		err = store.Recover(ctx)
		release()

		if err != nil {
			return app.ErrHistory
		}
	}

	a := newAPI(ctx, store)
	if profile != nil {
		a.profiles[rand.Text()] = *profile
	}

	host, token := listener.Addr().String(), rand.Text()
	srv := &http.Server{Handler: a.handler(host, token), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute}

	fmt.Fprintf(w, "FlowSpec  http://%s/#%s\n", host, token)
	stopped := make(chan error, 1)
	go func() { stopped <- srv.Serve(listener) }()

	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := srv.Shutdown(shutdown)
		a.workers.Wait()

		return err
	}
}
