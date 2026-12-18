package app

import (
	"net/url"

	"flowspec/internal/manifest"
)

type Entry struct {
	ID        string   `json:"id"`
	Method    string   `json:"method"`
	DependsOn []string `json:"depends_on,omitempty"`
	Cleanup   bool     `json:"cleanup,omitempty"`
	Source    string   `json:"source,omitempty"`
	Mutation  string   `json:"mutation,omitempty"`
}

type Preview struct {
	Target    string  `json:"target"`
	Steps     []Entry `json:"steps"`
	Requests  int     `json:"requests"`
	Write     bool    `json:"requires_write"`
	Generated int     `json:"generated"`
}

func (p *Prepared) Summary(expand bool) Preview {
	plan := Preview{Target: Origin(p.Profile.BaseURL)}

	for _, s := range p.plan.Scenarios {
		origin, generated := p.plan.Origins[s.ID]
		if generated && !expand {
			continue
		}

		step := item(s)
		if generated {
			step.Source = origin.ScenarioID
			step.Mutation = origin.Mutation.Kind
			plan.Generated++
		}

		plan.Steps = append(plan.Steps, step)
	}

	for _, s := range p.manifest.Cleanup {
		step := item(s)
		step.Cleanup = true
		plan.Steps = append(plan.Steps, step)
	}

	plan.Requests = len(plan.Steps)

	for _, s := range plan.Steps {
		switch s.Method {
		case "POST", "PATCH", "PUT", "DELETE":
			plan.Write = true
		}
	}

	return plan
}

func item(s manifest.Scenario) Entry {
	return Entry{ID: s.ID, Method: s.Request.Method, DependsOn: s.DependsOn}
}

func Origin(raw string) string {
	u, _ := url.Parse(raw)

	return u.Scheme + "://" + u.Host
}
