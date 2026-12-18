package variable

import (
	"strings"
	"testing"
)

func FuzzTemplate(f *testing.F) {
	f.Add("/users/${vars.id}?q=${vars.name}")
	f.Add("${vars.")
	f.Add("literal")

	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 16<<10 {
			return
		}

		get := func(_, _ string) (any, error) { return "a/b & c", nil }
		for _, kind := range []mode{typed, text, path} {
			result, err := render(input, kind, get)
			if !strings.Contains(input, "${") && (err != nil || result != input) {
				t.Fatal("literal alterado")
			}
		}
	})
}
