package cli

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"flowspec/internal/report"
	"flowspec/internal/version"
)

const createUser = `version: '1.0'
name: Example
variables:
  email: '${gen.email}'
scenarios:
- id: create
  name: Create
  request:
    method: POST
    path: /users
    body: {email: '${vars.email}'}
  assertions: [{type: status, value: 201}]
  capture: {id: /id}
cleanup:
- id: remove
  name: Remove
  request: {method: DELETE, path: '/users/${vars.id}'}
  assertions: [{type: status, value: 204}]
`

func readReport(t *testing.T, raw string) report.Run {
	t.Helper()

	var r report.Run
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}

	if r.ID == "" || r.Engine != version.Current || r.Schema != "1.0" || r.Status != "PASSED" {
		t.Fatal(raw)
	}

	return r
}

func TestReplay(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	ctx := t.Context()
	calls := make(chan string, 16)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "DELETE" {
			calls <- r.URL.Path
			w.WriteHeader(204)
			return
		}

		body, _ := io.ReadAll(r.Body)
		calls <- string(body)
		w.WriteHeader(201)
		io.WriteString(w, `{"id":"private-capture"}`)
	}))
	defer server.Close()

	profile := file(t, "name: Local\nallow_loopback: true\ndisposable: true\nbase_url: "+server.URL)
	raw := invoke(t, ctx, 0, "run", file(t, createUser), "--env", profile, "--confirm-write", "--report", "json")
	first := readReport(t, raw)
	if len(calls) != 2 || len(first.Plan) != 2 || first.Scenarios[0].HTTP != 201 || first.Cleanup[0].HTTP != 204 || first.Scenarios[0].Assertions[0].Status != "PASSED" {
		t.Fatal(raw)
	}

	body, cleanup := <-calls, <-calls
	stored := invoke(t, ctx, 0, "report", first.ID)
	junit := invoke(t, ctx, 0, "report", first.ID, "--format", "junit")
	if raw != stored || strings.Contains(raw+junit, "private-capture") || strings.Contains(raw+junit, "@example.com") {
		t.Fatal("relatório inconsistente ou com dados privados")
	}

	var suite struct {
		Tests int `xml:"tests,attr"`
	}
	if err := xml.Unmarshal([]byte(junit), &suite); err != nil || suite.Tests != 2 {
		t.Fatal(junit)
	}

	invoke(t, ctx, 2, "replay", first.ID)
	invoke(t, ctx, 2, "replay", "unknown")
	invoke(t, ctx, 2, "report", "unknown")
	if len(calls) != 0 {
		t.Fatal("requisição inesperada")
	}

	child := readReport(t, invoke(t, ctx, 0, "replay", first.ID, "--confirm-write", "--report", "json"))
	if child.Parent != first.ID || child.ID == first.ID || child.PlanHash != first.PlanHash || len(calls) != 2 || <-calls == body || <-calls != cleanup {
		t.Fatal(child)
	}

	exact := readReport(t, invoke(t, ctx, 0, "replay", first.ID, "--confirm-write", "--exact-inputs", "--report", "json"))
	if exact.ID == first.ID || len(calls) != 2 || <-calls != body {
		t.Fatal(exact)
	}

	if invoke(t, ctx, 0, "report", first.ID) != stored {
		t.Fatal("execução original modificada")
	}
}

func TestReplayUsesCurrentSecrets(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("TOKEN", "secret-value")
	headers := make(chan string, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers <- r.Header.Get("Authorization")
		io.WriteString(w, "private-response")
	}))
	defer server.Close()

	profile := file(t, "name: Local\nallow_loopback: true\nbase_url: "+server.URL+"\nallowed_secrets: [TOKEN]\nheaders: {Authorization: 'Bearer ${env.TOKEN}'}")
	ctx := t.Context()
	first := readReport(t, invoke(t, ctx, 0, "run", file(t, sample), "--env", profile, "--report", "json"))
	if len(headers) != 1 || <-headers != "Bearer secret-value" {
		t.Fatal("credencial inicial")
	}

	t.Setenv("TOKEN", "new-secret")
	invoke(t, ctx, 2, "replay", first.ID)
	invoke(t, ctx, 2, "replay", first.ID, "--env", profile, "--exact-inputs")

	raw := invoke(t, ctx, 0, "replay", first.ID, "--env", profile, "--report", "junit")
	if len(headers) != 1 || <-headers != "Bearer new-secret" || strings.Contains(raw, "new-secret") || strings.Contains(raw, "private-response") {
		t.Fatal("credencial incorreta ou exposta")
	}

	redacted := file(t, strings.Replace(sample, "/users", "'/users?key=sensitive'", 1))
	r := readReport(t, invoke(t, ctx, 0, "run", redacted, "--env", profile, "--report", "json"))
	invoke(t, ctx, 2, "replay", r.ID, "--env", profile)
	if len(headers) != 1 {
		t.Fatal("snapshot incompleto executado")
	}
}

func TestFailedExport(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	ctx := t.Context()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", "private-cookie")
		w.WriteHeader(200)
		io.WriteString(w, "private-response")
	}))
	defer server.Close()

	profile := file(t, "name: local\nallow_loopback: true\nbase_url: "+server.URL)
	path := file(t, sample+`- id: second
  name: Second
  depends_on: [read]
  request: {method: GET, path: /second}
  assertions: [{type: status, value: 200}]
- id: third
  name: Third
  depends_on: [second]
  request: {method: GET, path: /third}
  assertions: [{type: status, value: 404}]
`)

	raw := invoke(t, ctx, 1, "run", path, "--env", profile, "--report", "json")
	var result report.Run
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		t.Fatal(err)
	}

	if len(result.Failures) != 1 || strings.Join(result.Failures[0].Ancestors, ",") != "read,second" {
		t.Fatal(raw)
	}

	junit := invoke(t, ctx, 0, "report", result.ID, "--format", "junit")
	if !strings.Contains(junit, `failures="1"`) || strings.Contains(junit+raw, "private-") {
		t.Fatal(junit)
	}
}
