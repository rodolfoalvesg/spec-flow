package cli

import (
	"crypto/rand"
	"os"

	"flowspec/internal/assertion"
	"flowspec/internal/environment"
	"flowspec/internal/manifest"
	"flowspec/internal/planner"
	"flowspec/internal/variable"
)

type prepared struct {
	manifest    *manifest.Manifest
	profile     environment.Profile
	vars        *variable.Context
	headers     map[string]string
	plan        planner.ExpandedPlan
	runID, seed string
}

func prepare(path string, opts options) (*prepared, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer f.Close()

	m, err := manifest.Parse(f)
	if err != nil {
		return nil, err
	}

	p := &prepared{manifest: m, runID: rand.Text(), seed: rand.Text()}

	if opts.env != "" {
		p.profile, err = environment.Load(opts.env)
		if err != nil {
			return nil, err
		}
	}

	secrets, err := p.profile.Secrets()
	if err != nil {
		return nil, err
	}

	p.vars, err = variable.New(m.Variables, secrets, p.seed, p.runID)
	if err != nil {
		return nil, err
	}

	var defaults manifest.Scenario
	defaults.Request.Headers = p.profile.Headers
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
