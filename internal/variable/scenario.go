package variable

import (
	"bytes"
	"encoding/json"
	"slices"

	"flowspec/internal/manifest"
)

func DecodeJSON(raw []byte) (any, error) {
	if !json.Valid(raw) {
		return nil, ErrJSON
	}

	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()

	var value any
	if err := d.Decode(&value); err != nil {
		return nil, ErrJSON
	}

	return value, nil
}

func resolveJSON(raw json.RawMessage, get lookup) (json.RawMessage, error) {
	if raw == nil {
		return nil, nil
	}

	value, err := DecodeJSON(raw)
	if err != nil {
		return nil, err
	}

	result, err := transform(value, get)
	if err != nil {
		return nil, err
	}

	return json.Marshal(result)
}

func (c *Context) Resolve(s manifest.Scenario) (manifest.Scenario, error) {
	return resolveScenario(s, c.lookup)
}

func (c *Context) Validate(s manifest.Scenario, available map[string]bool) error {
	_, err := resolveScenario(s, func(ns, key string) (any, error) {
		if ns == "vars" && available[key] {
			return "placeholder", nil
		}

		return c.lookup(ns, key)
	})

	return err
}

func resolveScenario(s manifest.Scenario, get lookup) (manifest.Scenario, error) {
	remaining := budget(maxExpansion)
	get = remaining.bound(get)

	target, err := render(s.Request.Path, path, get)
	if err != nil {
		return manifest.Scenario{}, err
	}

	s.Request.Path = target.(string)
	if len(s.Request.Path) > maxExpansion {
		return manifest.Scenario{}, ErrLimit
	}

	headers := make(map[string]string, len(s.Request.Headers))

	for name, raw := range s.Request.Headers {
		value, err := render(raw, text, get)
		if err != nil {
			return manifest.Scenario{}, err
		}

		headers[name] = value.(string)
	}

	s.Request.Headers = headers
	s.Request.Body, err = resolveJSON(s.Request.Body, get)
	if err != nil {
		return manifest.Scenario{}, err
	}

	if len(s.Request.Body) > maxExpansion {
		return manifest.Scenario{}, ErrLimit
	}

	s.Assertions = slices.Clone(s.Assertions)

	for i, a := range s.Assertions {
		s.Assertions[i].Value, err = resolveJSON(a.Value, get)
		if err != nil {
			return manifest.Scenario{}, err
		}
	}

	return s, nil
}
