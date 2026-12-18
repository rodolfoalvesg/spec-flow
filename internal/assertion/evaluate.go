package assertion

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"flowspec/internal/engine"
	"flowspec/internal/manifest"
	"flowspec/internal/variable"
)

var (
	ErrMismatch = errors.New("expectativa não atendida")
	ErrInvalid  = errors.New("assertion inválida")
)

type Result struct {
	Expected, Observed string
	Index              int
	Type               string
	Err                error
}

func (e *Evaluator) Evaluate(s manifest.Scenario, obs engine.Observation, vars *variable.Context) ([]Result, error) {
	body := sync.OnceValues(func() (any, error) { return variable.DecodeJSON(obs.Body) })
	input := sync.OnceValue(func() map[string]any { return activation(s, obs, vars, body) })

	results := make([]Result, 0, len(s.Assertions))
	var outcome error

	for i, a := range s.Assertions {
		ok, err := e.check(a, obs, body, input)
		expected, observed := detail(a, obs.Status, ok, err)

		if err == nil && !ok {
			err = ErrMismatch
		}

		results = append(results, Result{Index: i, Type: a.Type, Expected: expected, Observed: observed, Err: err})

		if err != nil && (outcome == nil || errors.Is(outcome, ErrMismatch)) {
			outcome = fmt.Errorf("assertion %d (%s): %w", i+1, a.Type, err)
		}
	}

	return results, outcome
}

func (e *Evaluator) check(a manifest.Assertion, obs engine.Observation, body func() (any, error), input func() map[string]any) (bool, error) {
	switch a.Type {
	case "status":
		return equal(json.Number(fmt.Sprint(obs.Status)), a.Value)
	case "header_equals":
		var expected string
		if json.Unmarshal(a.Value, &expected) != nil {
			return false, ErrInvalid
		}

		for key, values := range obs.Headers {
			if strings.EqualFold(key, a.Header) && slices.Contains(values, expected) {
				return true, nil
			}
		}

		return false, nil
	case "exists", "equals":
		root, err := body()
		if err != nil {
			return false, err
		}

		value, err := variable.Pointer(root, a.Pointer)
		if err != nil {
			return false, nil
		}

		if a.Type == "exists" {
			return true, nil
		}

		return equal(value, a.Value)
	case "cel":
		return e.evaluateCEL(a.Expression, input())
	default:
		return false, ErrInvalid
	}
}
