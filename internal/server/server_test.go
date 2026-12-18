package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"flowspec/internal/storage/sqlite"
)

const host = "127.0.0.1:9090"

func setup(t *testing.T) (*api, http.Handler) {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	store, err := sqlite.Open(t.Context(), filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}

	a := newAPI(context.Background(), store)
	t.Cleanup(func() {
		a.workers.Wait()
		store.Close()
	})

	return a, a.handler(host, "session")
}

func request(t *testing.T, h http.Handler, path string, input any, want int) map[string]any {
	t.Helper()

	data, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}

	method := "GET"
	if input != nil {
		method = "POST"
	}

	req := httptest.NewRequest(method, "http://"+host+"/api/v1/"+path, strings.NewReader(string(data)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+host)
	req.Header.Set("X-FlowSpec-Token", "session")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != want {
		t.Fatalf("%s: HTTP %d, esperado %d: %s", path, w.Code, want, w.Body.String())
	}

	if strings.Contains(w.Body.String(), "sensitive-value") {
		t.Fatal("valor sensível exposto")
	}

	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	return result
}

func TestGuard(t *testing.T) {
	_, h := setup(t)

	for _, tc := range []struct {
		host, origin, token string
		want                int
	}{
		{host, "http://" + host, "", 401},
		{"other", "http://" + host, "session", 403},
		{host, "https://other", "session", 403},
		{host, "", "session", 403},
	} {
		r := httptest.NewRequest("POST", "http://"+tc.host+"/api/v1/plans", nil)
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-FlowSpec-Token", tc.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		if w.Code != tc.want || !strings.Contains(w.Header().Get("Content-Type"), "application/problem+json") {
			t.Fatal(w.Code, w.Header())
		}
	}

	request(t, h, "manifests", document{YAML: "wrong: true"}, 422)
	request(t, h, "manifests", document{YAML: strings.Repeat("a", 1<<20+1)}, 413)
	request(t, h, "environments", document{YAML: "name: Test\nbase_url: https://example.com\nallowed_secrets: [TOKEN]"}, 422)
	request(t, h, "runs?limit=101", nil, 422)
}

const manifestYAML = `version: '1.0'
name: API
scenarios:
- id: create
  name: Create
  request: {method: POST, path: /users}
  assertions: [{type: status, value: 201}]
`

func TestWorkflow(t *testing.T) {
	a, h := setup(t)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(201)
		w.Write([]byte("sensitive-value"))
	}))
	defer server.Close()

	profile := request(t, h, "environments", document{YAML: "name: Local\nbase_url: " + server.URL + "\nallow_loopback: true\nheaders: {Authorization: sensitive-value}"}, 201)
	m := request(t, h, "manifests", document{YAML: manifestYAML}, 201)
	ids := map[string]any{"manifest_id": m["id"], "environment_id": profile["id"]}
	planID := request(t, h, "plans", ids, 200)["plan_id"].(string)
	input := runInput{PlanID: planID}

	request(t, h, "runs", input, 409)
	if calls.Load() != 0 {
		t.Fatal("requisição antes da confirmação")
	}

	input.Confirm = true
	id := request(t, h, "runs", input, 202)["run_id"].(string)
	a.workers.Wait()

	result := request(t, h, "runs/"+id, nil, 200)
	if result["status"] != "PASSED" || calls.Load() != 1 {
		t.Fatal(result)
	}

	request(t, h, "runs/"+id+"/report", nil, 200)
	request(t, h, "runs", input, 404)

	expired := request(t, h, "plans", ids, 200)["plan_id"].(string)
	a.plans[expired] = plan{expires: time.Now().Add(-time.Minute)}
	request(t, h, "runs", runInput{PlanID: expired, Confirm: true}, 409)
}
