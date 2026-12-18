package planner

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"

	"flowspec/internal/manifest"
	"flowspec/internal/patterns"
	"flowspec/internal/variable"
)

type Origin struct {
	ScenarioID string
	RuleIndex  int
	Mutation   manifest.Rule
}

type ExpandedPlan struct {
	Scenarios []manifest.Scenario
	Origins   map[string]Origin
}

func Expand(m *manifest.Manifest, vars *variable.Context) (ExpandedPlan, error) {
	if len(m.Scenarios)+len(m.Expansion)+len(m.Cleanup) > maxScenarios {
		return ExpandedPlan{}, ErrLimit
	}

	base, err := Build(m, vars)
	if err != nil {
		return ExpandedPlan{}, err
	}

	used := reservedIDs(m)
	plan := ExpandedPlan{Origins: map[string]Origin{}}

	for _, s := range base {
		for i, rule := range m.Expansion {
			if rule.ScenarioID != s.ID {
				continue
			}

			generated, err := generate(s, rule, i, vars)
			if err != nil {
				return ExpandedPlan{}, fmt.Errorf("expansion[%d] (%s): %w", i, s.ID, err)
			}

			if used[generated.ID] {
				return ExpandedPlan{}, fmt.Errorf("%s: ID duplicado", generated.ID)
			}

			used[generated.ID] = true
			plan.Origins[generated.ID] = Origin{ScenarioID: s.ID, RuleIndex: i, Mutation: rule}
			plan.Scenarios = append(plan.Scenarios, generated)
		}

		plan.Scenarios = append(plan.Scenarios, s)
	}

	if len(plan.Origins) != len(m.Expansion) {
		return ExpandedPlan{}, fmt.Errorf("cenário base inexistente: %w", ErrDependency)
	}

	return plan, nil
}

func generate(base manifest.Scenario, rule manifest.Rule, index int, vars *variable.Context) (manifest.Scenario, error) {
	if rule.ExpectedStatus < 100 || rule.ExpectedStatus > 599 {
		return manifest.Scenario{}, patterns.ErrRule
	}

	resolved, err := vars.Resolve(base)
	if err != nil {
		return manifest.Scenario{}, err
	}

	if _, err := patterns.Mutate(resolved.Request.Body, rule); err != nil {
		return manifest.Scenario{}, err
	}

	hash := sha256.Sum256([]byte(base.ID))
	generated := base
	generated.ID = fmt.Sprintf("case_%x_%d", hash[:8], index)
	generated.Name = fmt.Sprintf("%s [%s %s]", base.Name, rule.Kind, rule.Pointer)
	generated.DependsOn = slices.Clone(base.DependsOn)
	generated.Capture = nil
	generated.Assertions = []manifest.Assertion{{Type: "status", Value: json.RawMessage(strconv.Itoa(rule.ExpectedStatus))}}

	return generated, nil
}

func reservedIDs(m *manifest.Manifest) map[string]bool {
	used := map[string]bool{}
	for _, group := range [][]manifest.Scenario{m.Scenarios, m.Cleanup} {
		for _, s := range group {
			used[s.ID] = true
		}
	}

	for _, r := range m.Requirements {
		used[r.ID] = true
	}

	return used
}
