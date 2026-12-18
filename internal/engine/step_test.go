package engine_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"flowspec/internal/engine"
	httpexecutor "flowspec/internal/executor/http"
	"flowspec/internal/manifest"
	"flowspec/internal/runner"
	"flowspec/internal/variable"
)

func usersFixture(t *testing.T) (*manifest.Manifest, *variable.Context, engine.Executor) {
	t.Helper()

	f, err := os.Open("../../examples/users.yaml")
	if err != nil {
		t.Fatal(err)
	}

	defer f.Close()

	m, err := manifest.Parse(f)
	if err != nil {
		t.Fatal(err)
	}

	vars, err := variable.New(m.Variables, nil, "seed", "run")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(userAPI())
	t.Cleanup(server.Close)

	executor, err := httpexecutor.New(t.Context(), httpexecutor.Environment{BaseURL: server.URL, AllowLoopback: true})
	if err != nil {
		t.Fatal(err)
	}

	return m, vars, executor
}

func TestUsersCRUD(t *testing.T) {
	m, vars, executor := usersFixture(t)

	result, err := runner.Run(t.Context(), m, vars, executor)
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != runner.Passed || len(result.Scenarios) != 5 || len(result.Cleanup) != 1 || result.Cleanup[0].Status != runner.Passed {
		t.Fatalf("CRUD: %+v", result)
	}
}

func userAPI() http.Handler {
	var user map[string]string
	var mu sync.Mutex
	mux := http.NewServeMux()

	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		if user != nil {
			w.WriteHeader(409)
			return
		}

		json.NewDecoder(r.Body).Decode(&user)
		user["id"] = "123"
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(user)
	})

	mux.HandleFunc("GET /users/123", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(user)
	})

	mux.HandleFunc("PUT /users/123", func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&user)
		json.NewEncoder(w).Encode(user)
	})

	mux.HandleFunc("DELETE /users/123", func(w http.ResponseWriter, r *http.Request) {
		user = nil
		w.WriteHeader(204)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		mux.ServeHTTP(w, r)
	})
}

type successfulExecutor struct{}

func (successfulExecutor) Execute(context.Context, engine.ResolvedRequest) (engine.Observation, error) {
	return engine.Observation{Status: 201, Body: []byte(`{"id":1}`)}, nil
}

func TestRejectedStepDoesNotPublish(t *testing.T) {
	vars, _ := variable.New(nil, nil, "", "")
	s := manifest.Scenario{Capture: map[string]string{"id": "/id"}}
	rejected := errors.New("assertion falhou")

	_, err := engine.ExecuteStep(t.Context(), successfulExecutor{}, vars, s, func(manifest.Scenario, engine.Observation) error {
		return rejected
	})
	if !errors.Is(err, rejected) {
		t.Fatal(err)
	}

	s.Request.Path = "/users/${vars.id}"
	if _, err := vars.Resolve(s); !errors.Is(err, variable.ErrMissing) {
		t.Fatal("captura publicada após falha")
	}
}
