package manifest

import (
	"crypto/sha256"
	"strings"
	"testing"
)

func FuzzParse(f *testing.F) {
	f.Add(valid)
	f.Add(valid + "name: duplicate")
	f.Add("version: [")

	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 16<<10 {
			return
		}

		m, err := Parse(strings.NewReader(raw))
		if err == nil && m.SHA256 != sha256.Sum256([]byte(raw)) {
			t.Fatal("hash diferente do conteúdo original")
		}
	})
}
