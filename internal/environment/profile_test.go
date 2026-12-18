package environment

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInvalidProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "env.yaml")

	for _, url := range []string{"ftp://example.com", "https://user:password@example.com", "http://localhost:70000", "http://localhost\nunknown: true", "http://localhost\n---\n{}"} {
		if err := os.WriteFile(path, []byte("name: test\nbase_url: "+url), 0600); err != nil {
			t.Fatal(err)
		}

		if _, err := Load(path); err == nil {
			t.Fatal("perfil inválido aceito")
		}
	}
}
