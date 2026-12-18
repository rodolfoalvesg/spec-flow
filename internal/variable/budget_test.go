package variable

import (
	"errors"
	"strings"
	"testing"

	"flowspec/internal/manifest"
)

func TestExpansionBudget(t *testing.T) {
	vars := map[string]any{"chunk": strings.Repeat("x", maxExpansion/2+1)}
	c, err := New(vars, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}

	var s manifest.Scenario
	s.Request.Body = []byte(`["${vars.chunk}","${vars.chunk}"]`)
	if _, err := c.Resolve(s); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}

	vars["copy"] = "${vars.chunk}${vars.chunk}"
	if _, err := New(vars, nil, "", ""); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
}

func TestCaptureBudget(t *testing.T) {
	c, _ := New(nil, nil, "", "")
	c.captureBudget = 3

	err := c.Capture(map[string]string{"a": "/a", "b": "/b"}, []byte(`{"a":"ab","b":"cd"}`))
	if !errors.Is(err, ErrLimit) || len(c.values) != 0 || c.captureBudget != 3 {
		t.Fatal("captura parcial")
	}
}
