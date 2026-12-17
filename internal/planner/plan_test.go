package planner

import (
	"errors"
	"testing"

	"flowspec/internal/manifest"
	"flowspec/internal/variable"
)

func TestBuild(t *testing.T) {
	vars, err := variable.New(nil, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}

	m := &manifest.Manifest{Scenarios: []manifest.Scenario{
		{ID: "verify", DependsOn: []string{"read"}},
		{ID: "create", Capture: map[string]string{"id": "/id"}},
		{ID: "read", DependsOn: []string{"create"}},
		{ID: "other"},
	}}
	m.Scenarios[0].Request.Path = "/users/${vars.id}"

	plan, err := Build(m, vars)
	if err != nil {
		t.Fatal(err)
	}

	for i, id := range []string{"create", "read", "verify", "other"} {
		if plan[i].ID != id {
			t.Fatalf("posição %d: %s", i, plan[i].ID)
		}
	}

	for name, tc := range map[string]struct {
		parent string
		want   error
	}{
		"cycle":     {"verify", ErrCycle},
		"missing":   {"unknown", ErrDependency},
		"unrelated": {"other", variable.ErrMissing},
	} {
		t.Run(name, func(t *testing.T) {
			m.Scenarios[0].DependsOn = []string{tc.parent}

			if _, err := Build(m, vars); !errors.Is(err, tc.want) {
				t.Fatalf("erro: %v", err)
			}
		})
	}
}
