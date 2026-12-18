package variable

import (
	"flowspec/internal/security"
	"maps"
)

func (c *Context) ContainsSecret(value string) bool {
	return c.known(value)
}

func (c *Context) PublicValues() map[string]any {
	result := maps.Clone(c.values)

	for key, value := range result {
		if security.SensitiveKey(key) || c.ContainsSecret(key) || c.sensitive(value) {
			delete(result, key)
		}
	}

	return result
}

func (c *Context) sensitive(value any) bool {
	switch v := value.(type) {
	case string:
		return c.ContainsSecret(v)
	case []any:
		for _, item := range v {
			if c.sensitive(item) {
				return true
			}
		}
	case map[string]any:
		for key, item := range v {
			if security.SensitiveKey(key) || c.ContainsSecret(key) || c.sensitive(item) {
				return true
			}
		}
	}

	return false
}
