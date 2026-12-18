package variable

import (
	"maps"
	"net/url"
	"strings"
)

func (c *Context) ContainsSecret(value string) bool {
	for _, secret := range c.secrets {
		if secret != "" && (strings.Contains(value, secret) || strings.Contains(value, url.PathEscape(secret)) || strings.Contains(value, url.QueryEscape(secret))) {
			return true
		}
	}

	return false
}

func (c *Context) PublicValues() map[string]any {
	result := maps.Clone(c.values)

	for key, value := range result {
		if c.ContainsSecret(key) || c.sensitive(value) {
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
			if c.ContainsSecret(key) || c.sensitive(item) {
				return true
			}
		}
	}

	return false
}
