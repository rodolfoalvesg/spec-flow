package httpexecutor

import (
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"flowspec/internal/engine"
)

func localExecutor(t *testing.T, handler http.HandlerFunc) *Executor {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	e, err := New(t.Context(), Environment{BaseURL: server.URL, AllowLoopback: true, Headers: map[string]string{"X-Test": "env"}})
	if err != nil {
		t.Fatal(err)
	}

	return e
}

func TestPost(t *testing.T) {
	const body = `{"name":"Test"}`

	e := localExecutor(t, func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil || string(data) != body || r.Method != "POST" || r.RequestURI != "/users?q=a%20b" {
			t.Error("request inválido")
		}

		if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("X-Test") != "scenario" {
			t.Error("headers inválidos")
		}

		w.Header().Add("X-Result", "a")
		w.Header().Add("X-Result", "b")
		w.WriteHeader(409)
		io.WriteString(w, "conflict")
	})

	obs, err := e.Execute(t.Context(), engine.ResolvedRequest{
		Method: "POST", Path: "/users?q=a%20b", Body: []byte(body),
		Headers: map[string]string{"x-test": "scenario"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if obs.Status != 409 || string(obs.Body) != "conflict" || len(obs.Headers["X-Result"]) != 2 || obs.Duration <= 0 {
		t.Fatalf("observação inesperada: %+v", obs)
	}
}

func TestGetRedirect(t *testing.T) {
	e := localExecutor(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/start" {
			t.Error("request inesperado")
		}

		http.Redirect(w, r, "/end", 302)
	})

	obs, err := e.Execute(t.Context(), engine.ResolvedRequest{Method: "GET", Path: "/start"})
	if err != nil || obs.Status != 302 {
		t.Fatalf("status %d, erro %v", obs.Status, err)
	}
}

func TestResponseLimit(t *testing.T) {
	e := localExecutor(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		gz := gzip.NewWriter(w)
		defer gz.Close()

		io.WriteString(gz, strings.Repeat("x", MaxResponseBytes))
		if r.URL.Path == "/large" {
			io.WriteString(gz, "x")
		}
	})

	obs, err := e.Execute(t.Context(), engine.ResolvedRequest{Method: "GET", Path: "/"})
	if err != nil || len(obs.Body) != MaxResponseBytes {
		t.Fatalf("limite exato: %v", err)
	}

	_, err = e.Execute(t.Context(), engine.ResolvedRequest{Method: "GET", Path: "/large"})
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("excesso: %v", err)
	}
}

func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	e := localExecutor(t, func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()

		if r.URL.Path == "/cancel" {
			cancel()
		}

		<-r.Context().Done()
	})

	_, err := e.Execute(ctx, engine.ResolvedRequest{Method: "GET", Path: "/cancel"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelamento: %v", err)
	}

	_, err = e.Execute(t.Context(), engine.ResolvedRequest{Method: "GET", Path: "/timeout", Timeout: 100 * time.Millisecond})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout: %v", err)
	}
}

func TestInvalidTLS(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()

	e, err := New(t.Context(), Environment{BaseURL: server.URL, AllowLoopback: true})
	if err != nil {
		t.Fatal(err)
	}

	_, err = e.Execute(t.Context(), engine.ResolvedRequest{Method: "GET", Path: "/"})
	if !errors.Is(err, ErrTransport) {
		t.Fatalf("TLS: %v", err)
	}
}
