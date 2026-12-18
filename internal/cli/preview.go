package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"

	"flowspec/internal/manifest"
)

type entry struct {
	ID        string   `json:"id"`
	Method    string   `json:"method"`
	DependsOn []string `json:"depends_on,omitempty"`
	Cleanup   bool     `json:"cleanup,omitempty"`
	Source    string   `json:"source,omitempty"`
	Mutation  string   `json:"mutation,omitempty"`
}

type preview struct {
	Target    string  `json:"target"`
	Steps     []entry `json:"steps"`
	Requests  int     `json:"requests"`
	Write     bool    `json:"requires_write"`
	Generated int     `json:"generated"`
}

func (p *prepared) summary(expand bool) preview {
	u, _ := url.Parse(p.profile.BaseURL)
	plan := preview{Target: u.Scheme + "://" + u.Host}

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

func item(s manifest.Scenario) entry {
	return entry{ID: s.ID, Method: s.Request.Method, DependsOn: s.DependsOn}
}

func (p *prepared) preview(w io.Writer, opts options) error {
	plan := p.summary(opts.expand)
	var b strings.Builder
	fmt.Fprintf(&b, "Destino %s • até %d requisições • %d casos gerados\n", plan.Target, plan.Requests, plan.Generated)

	for i, s := range plan.Steps {
		fmt.Fprintf(&b, "%2d  %-7s %s", i+1, s.Method, s.ID)

		if s.Source != "" {
			fmt.Fprintf(&b, " (%s de %s)", s.Mutation, s.Source)
		}

		if len(s.DependsOn) > 0 {
			fmt.Fprintf(&b, " ← %s", strings.Join(s.DependsOn, ", "))
		}

		if s.Cleanup {
			b.WriteString(" [cleanup]")
		}

		b.WriteByte('\n')
	}

	if plan.Write {
		b.WriteString("Escrita prevista. Para executar, use --confirm-write.\n")
	}

	return output(w, opts.report, plan, b.String())
}

func output(w io.Writer, format string, value any, text string) error {
	if format == "json" {
		return json.NewEncoder(w).Encode(value)
	}

	_, err := io.WriteString(w, text)

	return err
}
