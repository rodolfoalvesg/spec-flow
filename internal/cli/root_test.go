package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"flowspec/internal/app"
	"flowspec/internal/report"
)

const sample = `version: '1.0'
name: Test
scenarios:
- id: read
  name: Read
  request: {method: GET, path: /users}
  assertions: [{type: status, value: 200}]
`

func file(t *testing.T, body string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "input.yaml")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}

	return path
}

func invoke(t *testing.T, ctx context.Context, want int, args ...string) string {
	t.Helper()

	var out, stderr bytes.Buffer
	code := Execute(ctx, args, &out, &stderr)
	if code != want {
		t.Fatalf("%v: saída %d, esperado %d: %s %s", args, code, want, out.String(), stderr.String())
	}

	if strings.Contains(out.String()+stderr.String(), "secret-value") {
		t.Fatal("segredo exposto")
	}

	return out.String()
}

func TestExamples(t *testing.T) {
	ctx := t.Context()
	manifest := "../../examples/users.yaml"
	profile := "../../examples/local.yaml"

	invoke(t, ctx, 0, "validate", manifest)
	invoke(t, ctx, 2, "validate", file(t, "name: invalid"))
	invoke(t, ctx, 2, "plan", manifest)
	invoke(t, ctx, 2, "run", manifest, "--env", profile)

	raw := invoke(t, ctx, 0, "plan", manifest, "--env", profile, "--expand", "--report", "json")
	var plan app.Preview
	if err := json.Unmarshal([]byte(raw), &plan); err != nil || plan.Requests != 8 || plan.Generated != 2 || !plan.Write || !plan.Steps[7].Cleanup {
		t.Fatal(raw)
	}
}

func TestRun(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("TOKEN", "secret-value")
	var calls atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer secret-value" {
			t.Error("header ausente")
		}

		w.WriteHeader(200)
		w.Write([]byte("secret-value"))
	}))
	defer server.Close()

	profile := file(t, "name: Local\nallow_loopback: true\nbase_url: "+server.URL+"\nallowed_secrets: [TOKEN]\nheaders: {Authorization: 'Bearer ${env.TOKEN}'}")
	ctx := t.Context()
	write := file(t, strings.Replace(sample, "GET", "POST", 1))
	cleanup := file(t, sample+`cleanup:
- id: remove
  name: Remove
  request: {method: DELETE, path: /users}
  assertions: [{type: status, value: 200}]
`)

	invoke(t, ctx, 0, "plan", write, "--env", profile)
	invoke(t, ctx, 2, "run", write, "--env", profile)
	invoke(t, ctx, 2, "run", cleanup, "--env", profile)

	stopped, cancel := context.WithCancel(ctx)
	cancel()
	invoke(t, stopped, 130, "run", file(t, sample), "--env", profile)

	if calls.Load() != 0 {
		t.Fatal("request sem autorização")
	}

	raw := invoke(t, ctx, 0, "run", write, "--env", profile, "--confirm-write", "--report", "json")
	var result report.Run
	if err := json.Unmarshal([]byte(raw), &result); err != nil || result.Status != "PASSED" || calls.Load() != 1 {
		t.Fatal(raw)
	}

	invoke(t, ctx, 1, "run", file(t, strings.Replace(sample, "200", "409", 1)), "--env", profile)
	invoke(t, ctx, 3, "run", file(t, strings.Replace(sample, "status, value: 200", "exists, pointer: /id", 1)), "--env", profile)
}

func TestLock(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	release, err := app.Lock()
	if err != nil {
		t.Fatal(err)
	}

	defer release()

	invoke(t, t.Context(), 3, "run", file(t, sample), "--env", "../../examples/local.yaml")
}
