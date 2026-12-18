package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"flowspec/internal/app"
	"flowspec/internal/storage/sqlite"
)

func TestHistory(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	t.Setenv("TOKEN", "secret-value")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("private-response"))
	}))
	defer server.Close()

	profile := file(t, "name: Local\nallow_loopback: true\nbase_url: "+server.URL+"\nallowed_secrets: [TOKEN]\nheaders: {X-Token: '${env.TOKEN}'}")
	path := file(t, strings.Replace(sample, "path: /users", "path: '/users?token=private-query', headers: {Authorization: 'private-header'}", 1))

	ctx := t.Context()
	invoke(t, ctx, 0, "plan", path, "--env", profile)
	if _, err := os.Stat(filepath.Join(dir, "flowspec")); !os.IsNotExist(err) {
		t.Fatal("plan alterou histórico")
	}

	invoke(t, ctx, 0, "run", path, "--env", profile)
	invoke(t, ctx, 0, "run", path, "--env", profile)
	raw := invoke(t, ctx, 0, "history", "--report", "json", "--prune")

	var entries []sqlite.Entry
	if err := json.Unmarshal([]byte(raw), &entries); err != nil || len(entries) != 2 || entries[0].ID == entries[1].ID || entries[0].Status != "PASSED" {
		t.Fatal(raw)
	}

	db, err := os.ReadFile(filepath.Join(dir, "flowspec", "history.db"))
	if err != nil {
		t.Fatal(err)
	}

	for _, secret := range []string{"secret-value", "private-response", "private-query", "private-header"} {
		if bytes.Contains(db, []byte(secret)) {
			t.Fatal("valor sensível persistido")
		}
	}
}

func TestHistoryDuringExecution(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	ctx := t.Context()
	store, err := app.OpenHistory(ctx)
	if err != nil {
		t.Fatal(err)
	}

	defer store.Close()

	release, err := app.Lock()
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Start(ctx, sqlite.Snapshot{ID: "active", Plan: "{}", Environment: "{}", Content: "{}"}); err != nil {
		t.Fatal(err)
	}

	active := invoke(t, ctx, 0, "history", "--prune")
	release()

	if !strings.Contains(active, "RUNNING") {
		t.Fatal(active)
	}

	interrupted := invoke(t, ctx, 0, "history")
	if !strings.Contains(interrupted, "INTERRUPTED") {
		t.Fatal(interrupted)
	}
}

func TestCustomRedactionInHistory(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	ctx := t.Context()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-API-Key", "private-value")
	}))
	defer server.Close()

	profile := file(t, "name: Test\nallow_loopback: true\nbase_url: "+server.URL+"\nredact_pointers: ['/variables/customer']")
	raw := strings.Replace(sample, "type: status, value: 200", "type: header_equals, header: X-API-Key, value: private-value", 1)
	raw += "variables: {customer: private-customer}\n"

	result := readReport(t, invoke(t, ctx, 0, "run", file(t, raw), "--env", profile, "--report", "json"))
	store, err := app.OpenHistory(ctx)
	if err != nil {
		t.Fatal(err)
	}

	defer store.Close()

	source, err := store.ReplaySource(ctx, result.ID)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(source.Content, "private-") || strings.Count(source.Content, "[REDACTED]") != 2 {
		t.Fatal("snapshot contém campo sensível")
	}
}
