package assertion

import (
	"encoding/json"
	"strconv"

	"flowspec/internal/manifest"
)

// Only status codes and comparison outcomes are safe to persist.
func detail(a manifest.Assertion, status int, ok bool, err error) (string, string) {
	var expected, observed string

	switch a.Type {
	case "status":
		var code int
		if json.Unmarshal(a.Value, &code) == nil {
			expected = strconv.Itoa(code)
		}

		observed = strconv.Itoa(status)
	case "exists":
		expected, observed = "presente", "ausente"
		if ok {
			observed = expected
		}
	case "equals", "header_equals":
		expected, observed = "igualdade", "diferente"
		if ok {
			observed = "igual"
		}
	case "cel":
		expected, observed = "true", strconv.FormatBool(ok)
	}

	if err != nil {
		observed = "erro de avaliação"
	}

	return expected, observed
}
