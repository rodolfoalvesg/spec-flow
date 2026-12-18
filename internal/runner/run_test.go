package runner

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"flowspec/internal/assertion"
	"flowspec/internal/engine"
	"flowspec/internal/manifest"
	"flowspec/internal/variable"
)

type fake func(context.Context, engine.ResolvedRequest) (engine.Observation, error)

func (f fake) Execute(ctx context.Context, r engine.ResolvedRequest) (engine.Observation, error) {
	return f(ctx, r)
}

func scenario(id string, parents ...string) manifest.Scenario {
	s := manifest.Scenario{ID: id, DependsOn: parents, Assertions: []manifest.Assertion{{Type: "status", Value: json.RawMessage("200")}}}
	s.Request.Path = "/" + id

	return s
}

func TestFailureAndCleanup(t *testing.T) {
	m := &manifest.Manifest{
		Scenarios: []manifest.Scenario{scenario("create"), scenario("read", "create"), scenario("other")},
		Cleanup:   []manifest.Scenario{scenario("delete"), scenario("final")},
	}
	m.Scenarios[0].Capture = map[string]string{"id": "/id"}
	m.Cleanup[0].Request.Path = "/delete/${vars.id}"

	for _, cleanupFails := range []bool{false, true} {
		vars, _ := variable.New(nil, nil, "", "")
		var calls []string

		result, err := Run(t.Context(), m, vars, fake(func(ctx context.Context, r engine.ResolvedRequest) (engine.Observation, error) {
			calls = append(calls, r.Path)
			status := 200

			if r.Path == "/create" || cleanupFails && r.Path == "/final" {
				status = 409
			}

			return engine.Observation{Status: status, Body: []byte(`{"id":1}`)}, nil
		}))
		if err != nil {
			t.Fatal(err)
		}

		if !slices.Equal(calls, []string{"/create", "/other", "/final"}) {
			t.Fatal(calls)
		}

		want := Failed
		if cleanupFails {
			want = Error
		}

		if result.Status != want || result.Scenarios[0].Status != Failed || result.Scenarios[1].Status != Blocked || result.Scenarios[2].Status != Passed || result.Cleanup[0].Status != Skipped {
			t.Fatalf("%+v", result)
		}
	}
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	m := &manifest.Manifest{Scenarios: []manifest.Scenario{scenario("first"), scenario("second")}, Cleanup: []manifest.Scenario{scenario("cleanup")}}
	vars, _ := variable.New(nil, nil, "", "")

	result, err := Run(ctx, m, vars, fake(func(ctx context.Context, r engine.ResolvedRequest) (engine.Observation, error) {
		if r.Path == "/first" {
			cancel()
			return engine.Observation{}, ctx.Err()
		}

		if _, ok := ctx.Deadline(); !ok || ctx.Err() != nil || r.Path != "/cleanup" {
			t.Fatal("contexto de limpeza inválido")
		}

		return engine.Observation{Status: 200}, nil
	}))
	if err != nil || result.Status != Cancelled || result.Scenarios[1].Status != Cancelled || result.Cleanup[0].Status != Passed {
		t.Fatalf("%+v %v", result, err)
	}
}

func TestCompileBeforeIO(t *testing.T) {
	m := &manifest.Manifest{Scenarios: []manifest.Scenario{scenario("first")}, Cleanup: []manifest.Scenario{scenario("last")}}
	m.Cleanup[0].Assertions = []manifest.Assertion{{Type: "cel", Expression: "42"}}
	vars, _ := variable.New(nil, nil, "", "")

	_, err := Run(t.Context(), m, vars, fake(func(context.Context, engine.ResolvedRequest) (engine.Observation, error) {
		t.Fatal("request antes da validação")
		return engine.Observation{}, nil
	}))
	if !errors.Is(err, assertion.ErrInvalid) {
		t.Fatal(err)
	}
}

func TestTechnicalErrorAndCleanupOrder(t *testing.T) {
	m := &manifest.Manifest{
		Scenarios: []manifest.Scenario{scenario("broken"), scenario("dependent", "broken")},
		Cleanup:   []manifest.Scenario{scenario("one"), scenario("two")},
	}
	m.Scenarios[0].Assertions = []manifest.Assertion{{Type: "exists", Pointer: "/id"}}
	vars, _ := variable.New(nil, nil, "", "")
	var paths []string

	result, err := Run(t.Context(), m, vars, fake(func(ctx context.Context, r engine.ResolvedRequest) (engine.Observation, error) {
		paths = append(paths, r.Path)

		if r.Path == "/one" {
			return engine.Observation{}, errors.New("erro de transporte")
		}

		return engine.Observation{Status: 200, Body: []byte("invalid")}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(paths, []string{"/broken", "/one", "/two"}) {
		t.Fatal(paths)
	}

	if result.Status != Error || result.Scenarios[0].Status != Error || result.Scenarios[1].Status != Blocked || result.Cleanup[0].Status != Error || result.Cleanup[1].Status != Passed {
		t.Fatalf("%+v", result)
	}
}

func TestStorageFailureStopsScenarios(t *testing.T) {
	m := &manifest.Manifest{Scenarios: []manifest.Scenario{scenario("first"), scenario("second")}, Cleanup: []manifest.Scenario{scenario("cleanup")}}
	vars, _ := variable.New(nil, nil, "", "")
	var paths []string

	executor := fake(func(ctx context.Context, r engine.ResolvedRequest) (engine.Observation, error) {
		paths = append(paths, r.Path)

		return engine.Observation{Status: 200}, nil
	})

	failure := errors.New("storage")
	result, err := RunRecorded(t.Context(), m, vars, executor, func(ctx context.Context, s Step, cleanup bool) error {
		if cleanup {
			return nil
		}

		return failure
	})

	if !errors.Is(err, failure) || result.Status != Error || !slices.Equal(paths, []string{"/first", "/cleanup"}) {
		t.Fatal(result, err, paths)
	}
}
