package planner

import (
	"errors"
	"testing"

	"flowspec/internal/manifest"
	"flowspec/internal/patterns"
	"flowspec/internal/variable"
)

func TestExpansionValidation(t *testing.T) {
	vars, _ := variable.New(nil, nil, "", "")
	base := manifest.Scenario{ID: "base"}
	base.Request.Body = []byte(`{"name":"abc"}`)

	rule := manifest.Rule{ScenarioID: "base", Pointer: "/name", Kind: "required", ExpectedStatus: 422}
	m := &manifest.Manifest{Scenarios: []manifest.Scenario{base}, Expansion: []manifest.Rule{rule}}

	first, err := Expand(m, vars)
	if err != nil {
		t.Fatal(err)
	}

	second, err := Expand(m, vars)
	if err != nil {
		t.Fatal(err)
	}

	generated := first.Scenarios[0]
	if generated.ID != second.Scenarios[0].ID || string(generated.Assertions[0].Value) != "422" || generated.Capture != nil {
		t.Fatal(generated)
	}

	m.Expansion[0].ExpectedStatus = 0
	if _, err := Expand(m, vars); !errors.Is(err, patterns.ErrRule) {
		t.Fatal(err)
	}

	m.Expansion[0] = rule
	m.Expansion[0].ScenarioID = "missing"
	if _, err := Expand(m, vars); !errors.Is(err, ErrDependency) {
		t.Fatal(err)
	}

	m.Expansion = make([]manifest.Rule, 500)
	if _, err := Expand(m, vars); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}

	m.Expansion = []manifest.Rule{rule}
	m.Scenarios[0].DependsOn = []string{"setup"}
	m.Scenarios[0].Request.Path = "/${vars.id}"
	m.Scenarios = append(m.Scenarios, manifest.Scenario{ID: "setup", Capture: map[string]string{"id": "/id"}})

	if _, err := Expand(m, vars); !errors.Is(err, variable.ErrMissing) {
		t.Fatal(err)
	}
}
