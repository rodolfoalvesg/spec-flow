package planner

import (
	"fmt"

	"flowspec/internal/manifest"
	"flowspec/internal/variable"
)

func Build(m *manifest.Manifest, vars *variable.Context) ([]manifest.Scenario, error) {
	if len(m.Scenarios)+len(m.Cleanup) > maxScenarios {
		return nil, ErrLimit
	}

	sorted, ancestors, err := order(m.Scenarios)
	if err != nil {
		return nil, err
	}

	owners := map[string]string{}
	for _, s := range sorted {
		for name := range s.Capture {
			owners[name] = s.ID
		}
	}

	for _, s := range sorted {
		available := map[string]bool{}

		for name, id := range owners {
			if ancestors[s.ID][id] {
				available[name] = true
			}
		}

		if err := vars.Validate(s, available); err != nil {
			return nil, fmt.Errorf("%s: %w", s.ID, err)
		}
	}

	available := map[string]bool{}
	for name := range owners {
		available[name] = true
	}

	for _, s := range m.Cleanup {
		if err := vars.Validate(s, available); err != nil {
			return nil, fmt.Errorf("%s: %w", s.ID, err)
		}

		for name := range s.Capture {
			available[name] = true
		}
	}

	return sorted, nil
}
