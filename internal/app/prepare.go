package app

import (
	"crypto/rand"

	"flowspec/internal/assertion"
	"flowspec/internal/environment"
	"flowspec/internal/manifest"
	"flowspec/internal/planner"
	"flowspec/internal/variable"
)

type Prepared struct {
	manifest                         *manifest.Manifest
	Profile                          environment.Profile
	vars                             *variable.Context
	headers                          map[string]string
	plan                             planner.ExpandedPlan
	RunID, Seed, Parent, GeneratorID string
}

func New(m *manifest.Manifest) *Prepared {
	id := rand.Text()

	return &Prepared{manifest: m, RunID: id, GeneratorID: id, Seed: rand.Text()}
}

func (p *Prepared) Compile() (*Prepared, error) {
	m := p.manifest
	secrets, err := p.Profile.Secrets()
	if err != nil {
		return nil, err
	}

	p.vars, err = variable.New(m.Variables, secrets, p.Seed, p.GeneratorID)
	if err != nil {
		return nil, err
	}

	var defaults manifest.Scenario
	defaults.Request.Headers = p.Profile.Headers
	resolved, err := p.vars.Resolve(defaults)
	if err != nil {
		return nil, err
	}

	p.headers = resolved.Request.Headers

	if _, err = assertion.Compile(m); err != nil {
		return nil, err
	}

	p.plan, err = planner.Expand(m, p.vars)
	if err != nil {
		return nil, err
	}

	return p, nil
}
