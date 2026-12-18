package security

import (
	"net/url"
	"strings"
)

func Matcher(secrets map[string]string) func(string) bool {
	values := map[string]bool{}

	for _, secret := range secrets {
		if secret != "" {
			values[secret] = true
			values[url.PathEscape(secret)] = true
			values[url.QueryEscape(secret)] = true
		}
	}

	return func(text string) bool {
		for value := range values {
			if strings.Contains(text, value) {
				return true
			}
		}

		return false
	}
}
