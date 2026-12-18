package engine_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"flowspec/internal/engine"
	httpexecutor "flowspec/internal/executor/http"
	"flowspec/internal/runner"
)

func TestUsersExpansion(t *testing.T) {
	m, vars, executor := usersFixture(t)
	var cases []string

	isolated := func(ctx context.Context, id string, r engine.ResolvedRequest) (engine.Observation, error) {
		cases = append(cases, id)
		var user map[string]string
		if err := json.Unmarshal(r.Body, &user); err != nil {
			t.Fatal(err)
		}

		if user["email"] == "" {
			t.Fatal("email ausente")
		}

		var handler http.Handler = userAPI()
		if len(cases) == 1 {
			if _, ok := user["name"]; ok {
				t.Fatal("nome deveria estar ausente")
			}
		} else {
			if user["name"] != "xx" {
				t.Fatal(user)
			}

			handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(400) })
		}

		server := httptest.NewServer(handler)
		defer server.Close()

		client, err := httpexecutor.New(ctx, httpexecutor.Environment{BaseURL: server.URL, AllowLoopback: true})
		if err != nil {
			return engine.Observation{}, err
		}

		return client.Execute(ctx, r)
	}

	options := runner.ExpansionOptions{Enabled: true, Disposable: true, ExecuteIsolated: isolated}
	result, err := runner.RunExpanded(t.Context(), m, vars, executor, options)
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != runner.Failed || len(cases) != 2 || len(result.Scenarios) != 7 || result.Cleanup[0].Status != runner.Passed {
		t.Fatalf("%+v", result)
	}

	if result.Scenarios[0].Status != runner.Failed || result.Scenarios[2].ID != "create" {
		t.Fatal(result.Scenarios)
	}

	for i, step := range result.Scenarios {
		if i > 0 && step.Status != runner.Passed {
			t.Fatal(step)
		}

		if i < 2 && (step.ID != cases[i] || step.Origin == nil || step.Origin.ScenarioID != "create" || step.Origin.RuleIndex != i || step.Origin.Mutation != m.Expansion[i]) {
			t.Fatal(step)
		}
	}
}
