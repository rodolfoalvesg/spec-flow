package cli

import (
	"os"

	"flowspec/internal/app"
	"flowspec/internal/environment"
	"flowspec/internal/manifest"
)

func prepare(path string, opts options) (*app.Prepared, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer f.Close()

	m, err := manifest.Parse(f)
	if err != nil {
		return nil, err
	}

	p := app.New(m)

	if opts.env != "" {
		p.Profile, err = environment.Load(opts.env)
		if err != nil {
			return nil, err
		}
	}

	return p.Compile()
}
