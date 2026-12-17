package assertion

import (
	"encoding/json"
	"errors"
	"testing"

	"flowspec/internal/engine"
	"flowspec/internal/manifest"
	"flowspec/internal/variable"
)

func TestAssertions(t *testing.T) {
	vars, _ := variable.New(nil, nil, "", "")
	obs := engine.Observation{Status: 409, Headers: map[string][]string{"X-Test": {"a", "b"}}, Body: []byte(`{"a":null,"b":[9007199254740993,1.23]}`)}
	rules := []manifest.Assertion{
		{Type: "status", Value: json.RawMessage("409")},
		{Type: "exists", Pointer: "/a"},
		{Type: "header_equals", Header: "x-test", Value: json.RawMessage(`"b"`)},
		{Type: "equals", Pointer: "/b", Value: json.RawMessage(`[9007199254740993,1.230]`)},
		{Type: "exists", Pointer: "/missing"},
		{Type: "equals", Pointer: "/b/0", Value: json.RawMessage("9007199254740992")},
		{Type: "equals", Pointer: "/b/1", Value: json.RawMessage(`"1.23"`)},
	}

	results, err := new(Evaluator).Evaluate(manifest.Scenario{Assertions: rules}, obs, vars)
	if !errors.Is(err, ErrMismatch) || len(results) != len(rules) {
		t.Fatal(err)
	}

	for i, r := range results {
		if (i < 4) != (r.Err == nil) {
			t.Errorf("assertion %d: %v", i, r.Err)
		}
	}

	obs.Body = []byte("invalid")
	_, err = new(Evaluator).Evaluate(manifest.Scenario{Assertions: rules}, obs, vars)
	if !errors.Is(err, variable.ErrJSON) {
		t.Fatal(err)
	}
}

func TestCEL(t *testing.T) {
	vars, _ := variable.New(map[string]any{"token": "${env.SECRET}", "id": 1}, map[string]string{"SECRET": "password"}, "", "")

	for _, tc := range []struct {
		expr, body string
		want       error
	}{
		{"response.status == 409 && request.method == 'POST' && response.body.id == vars.id", `{"id":1}`, nil},
		{"response.status == 409", "plain", nil},
		{"response.status == 201", "", ErrMismatch},
		{"response.body.id == 1", "invalid", ErrCEL},
		{"response.body.id == 1", `{"id":99999999999999999999999}`, ErrCEL},
		{"!('token' in vars) && !('Authorization' in request.headers)", "", nil},
		{"response.body.secret == 'password'", `{"secret":"password"}`, ErrCEL},
		{"1 / 0 == 1", "", ErrCEL},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			s := manifest.Scenario{Assertions: []manifest.Assertion{{Type: "cel", Expression: tc.expr}}}
			s.Request.Method = "POST"
			s.Request.Headers = map[string]string{"Authorization": "Bearer password"}

			e, err := Compile(&manifest.Manifest{Scenarios: []manifest.Scenario{s}})
			if err != nil {
				t.Fatal(err)
			}

			_, err = e.Evaluate(s, engine.Observation{Status: 409, Body: []byte(tc.body)}, vars)
			if !errors.Is(err, tc.want) {
				t.Fatalf("recebido %v, esperado %v", err, tc.want)
			}
		})
	}
}
