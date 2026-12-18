package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"flowspec/internal/cli"
	"flowspec/internal/report"
)

const token = "disposable-test-credential"

func pilotProfile(t *testing.T, url string) string {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("PILOT_TOKEN", token)
	t.Setenv("XDG_STATE_HOME", dir)
	profile, err := os.ReadFile("local.yaml")
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "profile.yaml")
	local := strings.Replace(string(profile), "http://127.0.0.1:8080", url, 1)
	if err := os.WriteFile(path, []byte(local), 0600); err != nil {
		t.Fatal(err)
	}

	return path
}

func execute(t *testing.T, want int, args ...string) report.Run {
	t.Helper()

	var out, diagnostics bytes.Buffer
	code := cli.Execute(t.Context(), args, &out, &diagnostics)
	if strings.Contains(out.String()+diagnostics.String(), token) {
		t.Fatal("credencial exposta")
	}

	if code != want {
		t.Fatalf("código %d, esperado %d, %s %s", code, want, &diagnostics, &out)
	}

	var run report.Run
	if err := json.Unmarshal(out.Bytes(), &run); err != nil {
		t.Fatal(err)
	}

	return run
}

func TestPilot(t *testing.T) {
	handler := api(token)
	removed := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			select {
			case removed <- r.URL.Path:
			default:
				t.Error("limpeza extra")
			}
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()

	for _, tc := range []struct {
		file           string
		steps, cleanup int
	}{
		{"../users.yaml", 5, 1}, {"auth.yaml", 2, 0}, {"payments.yaml", 5, 1},
	} {
		t.Run(tc.file, func(t *testing.T) {
			run := execute(t, 0, "run", tc.file, "--env", pilotProfile(t, server.URL), "--confirm-write", "--report", "json")
			if run.Status != "PASSED" || len(run.Scenarios) != tc.steps || len(run.Cleanup) != tc.cleanup {
				t.Fatalf("resultado inesperado %+v", run)
			}

			if tc.cleanup == 0 {
				return
			}

			select {
			case path := <-removed:
				response, err := server.Client().Get(server.URL + path)
				if err != nil {
					t.Fatal(err)
				}
				defer response.Body.Close()

				if response.StatusCode != http.StatusNotFound {
					t.Fatal("registro ainda disponível")
				}
			default:
				t.Fatal("limpeza ausente")
			}
		})
	}
}

func TestAnonymousAccessDetected(t *testing.T) {
	var fixed atomic.Bool
	handler := api(token)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !fixed.Load() && r.URL.Path == "/me" && r.Header.Get("Authorization") == "" {
			w.WriteHeader(http.StatusOK)
			return
		}

		handler.ServeHTTP(w, r)
	}))
	defer server.Close()

	profile := pilotProfile(t, server.URL)
	run := execute(t, 1, "run", "auth.yaml", "--env", profile, "--report", "json")
	if run.Status != "FAILED" || len(run.Scenarios) != 2 || run.Scenarios[0].ID != "anonymous" || run.Scenarios[0].Status != "FAILED" {
		t.Fatalf("defeito não identificado %+v", run)
	}

	if run.Scenarios[1].Status != "PASSED" {
		t.Fatal("caso independente não executado")
	}

	stored := execute(t, 0, "report", run.ID)
	if stored.Status != "FAILED" || stored.ID != run.ID {
		t.Fatal("relatório divergente")
	}

	fixed.Store(true)
	replay := execute(t, 0, "replay", run.ID, "--env", profile, "--report", "json")
	if replay.Status != "PASSED" || replay.Parent != run.ID || replay.ID == run.ID {
		t.Fatal("replay inválido")
	}
}
