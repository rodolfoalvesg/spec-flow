package engine_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"flowspec/internal/engine"
	httpexecutor "flowspec/internal/executor/http"
	"flowspec/internal/manifest"
	"flowspec/internal/planner"
	"flowspec/internal/variable"
)

func TestUsersCRUD(t *testing.T) {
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

	plan, err := planner.Build(m, vars)
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(userAPI())
	defer server.Close()

	executor, err := httpexecutor.New(t.Context(), httpexecutor.Environment{BaseURL: server.URL, AllowLoopback: true})
	if err != nil {
		t.Fatal(err)
	}

	for _, s := range append(plan, m.Cleanup...) {
		if _, err := engine.ExecuteStep(t.Context(), executor, vars, s, checkUser); err != nil {
			t.Fatalf("%s: %v", s.ID, err)
		}
	}
}

func checkUser(s manifest.Scenario, obs engine.Observation) error {
	if string(s.Assertions[0].Value) != fmt.Sprint(obs.Status) {
		return fmt.Errorf("status %d", obs.Status)
	}

	if len(s.Assertions) == 1 {
		return nil
	}

	var user map[string]string
	if err := json.Unmarshal(obs.Body, &user); err != nil {
		return err
	}

	a := s.Assertions[1]
	if a.Type == "exists" && user["id"] == "" {
		return errors.New("ID ausente")
	}

	if a.Type == "equals" {
		var expected string
		if err := json.Unmarshal(a.Value, &expected); err != nil {
			return err
		}

		if expected == "" || user[a.Pointer[1:]] != expected {
			return errors.New("campo inesperado")
		}
	}

	return nil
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
