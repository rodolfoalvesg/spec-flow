package manifest

// Requirements, scenarios and cleanup share IDs. Captures share names with variables.
func (m *Manifest) validateNames() error {
	ids := make(map[string]bool)
	for _, r := range m.Requirements {
		if ids[r.ID] {
			return &ParseError{Reason: "ID duplicado"}
		}

		ids[r.ID] = true
	}

	names := make(map[string]bool)
	for name := range m.Variables {
		names[name] = true
	}

	for _, group := range [][]Scenario{m.Scenarios, m.Cleanup} {
		for _, scenario := range group {
			if ids[scenario.ID] {
				return &ParseError{Reason: "ID duplicado"}
			}

			ids[scenario.ID] = true

			if err := registerCaptures(names, scenario.Capture); err != nil {
				return err
			}
		}
	}

	return nil
}

func registerCaptures(names map[string]bool, captures map[string]string) error {
	for name := range captures {
		if names[name] {
			return &ParseError{Reason: "nome de captura duplicado"}
		}

		names[name] = true
	}

	return nil
}
