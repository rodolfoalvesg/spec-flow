package variable

import (
	"fmt"
	"maps"
)

type Context struct {
	values  map[string]any
	secrets map[string]string
}

// New receives only secrets authorized by the environment profile.
func New(vars map[string]any, secrets map[string]string, seed, runID string) (*Context, error) {
	c := &Context{values: map[string]any{}, secrets: maps.Clone(secrets)}
	d := declarations{Context: c, raw: vars, seed: seed, runID: runID, visiting: map[string]bool{}}

	for name := range vars {
		if _, err := d.resolve(name); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}

	return c, nil
}

type declarations struct {
	*Context
	seed, runID string
	raw         map[string]any
	visiting    map[string]bool
}

func (d *declarations) resolve(name string) (any, error) {
	if value, ok := d.values[name]; ok {
		return value, nil
	}

	raw, exists := d.raw[name]
	if !exists {
		return nil, ErrMissing
	}

	if d.visiting[name] {
		return nil, ErrTemplate
	}

	d.visiting[name] = true
	value, err := transform(raw, func(ns, key string) (any, error) {
		switch ns {
		case "vars":
			return d.resolve(key)
		case "gen":
			return generate(key, name, d.seed, d.runID)
		default:
			return d.lookup(ns, key)
		}
	})
	if err != nil {
		return nil, err
	}

	d.visiting[name] = false
	d.values[name] = value

	return value, nil
}

func (c *Context) lookup(ns, key string) (any, error) {
	switch ns {
	case "vars":
		v, ok := c.values[key]
		if !ok {
			return nil, ErrMissing
		}

		return v, nil
	case "env":
		v, ok := c.secrets[key]
		if !ok {
			return nil, ErrSecret
		}

		return v, nil
	default:
		return nil, ErrTemplate
	}
}
