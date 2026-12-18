package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const slowManifest = `version: '1.0'
name: Streaming
scenarios:
- id: slow
  name: Slow
  request: {method: GET, path: /slow, timeout_ms: 15000}
  assertions: [{type: status, value: 200}]
- id: pending
  name: Pending
  request: {method: GET, path: /pending}
  assertions: [{type: status, value: 200}]
cleanup:
- id: release
  name: Release
  request: {method: DELETE, path: /release}
  assertions: [{type: status, value: 204}]
`

func stream(t *testing.T, url, cursor string, want int) *http.Response {
	t.Helper()

	r, err := http.NewRequestWithContext(t.Context(), "GET", url, nil)
	if err != nil {
		t.Fatal(err)
	}

	r.Host = host
	r.Header.Set("X-FlowSpec-Token", "session")
	r.Header.Set("Last-Event-ID", cursor)

	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(r)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { resp.Body.Close() })

	if resp.StatusCode != want {
		t.Fatalf("HTTP %d, esperado %d", resp.StatusCode, want)
	}

	return resp
}

func nextEvent(t *testing.T, reader *bufio.Reader, seq int, kind string) string {
	t.Helper()

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}

		if line == "\n" || strings.HasPrefix(line, ":") {
			continue
		}

		if line != fmt.Sprintf("id: %d\n", seq) {
			t.Fatal(line)
		}

		name, _ := reader.ReadString('\n')
		data, _ := reader.ReadString('\n')

		if name != "event: "+kind+"\n" || !json.Valid([]byte(strings.TrimPrefix(data, "data: "))) || strings.Contains(data, "sensitive-value") {
			t.Fatal(name, data)
		}

		return data
	}
}

func TestReconnectCancelAndCleanup(t *testing.T) {
	a, h := setup(t)
	started := make(chan struct{})
	var released atomic.Int32

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/slow":
			close(started)
			<-r.Context().Done()
		case "/release":
			released.Add(1)
			w.WriteHeader(204)
		default:
			t.Error("cenário pendente enviado")
		}
	}))
	defer target.Close()

	server := httptest.NewServer(h)
	defer server.Close()

	env := request(t, h, "environments", document{YAML: "name: Local\nbase_url: " + target.URL + "\nallow_loopback: true\nheaders: {Authorization: sensitive-value}"}, 201)
	m := request(t, h, "manifests", document{YAML: slowManifest}, 201)
	plan := request(t, h, "plans", map[string]any{"manifest_id": m["id"], "environment_id": env["id"]}, 200)
	id := request(t, h, "runs", runInput{PlanID: plan["plan_id"].(string), Confirm: true}, 202)["run_id"].(string)
	url := server.URL + "/api/v1/runs/" + id + "/events"

	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("cenário não iniciado")
	}

	resp := stream(t, url, "", 200)
	if resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatal(resp.Header)
	}

	reader := bufio.NewReader(resp.Body)
	nextEvent(t, reader, 1, "run.started")
	resp.Body.Close()

	stream(t, url, "-1", 400)
	stream(t, url, "999", 400)
	request(t, h, "runs/unknown/cancel", struct{}{}, 404)

	resumed := stream(t, url, "1", 200)
	reader = bufio.NewReader(resumed.Body)
	if !strings.Contains(nextEvent(t, reader, 2, "scenario.started"), "slow") {
		t.Fatal("evento incorreto")
	}

	live := request(t, h, "runs/"+id, nil, 200)
	if live["cancellable"] != true {
		t.Fatal(live)
	}

	request(t, h, "runs/"+id+"/cancel", struct{}{}, 202)
	for i, kind := range []string{"scenario.finished", "scenario.finished", "scenario.started", "scenario.finished", "run.finished"} {
		data := nextEvent(t, reader, i+3, kind)
		if (i < 2 || i == 4) && !strings.Contains(data, "CANCELLED") {
			t.Fatal(data)
		}
	}

	if rest, err := io.ReadAll(reader); err != nil || strings.TrimSpace(string(rest)) != "" {
		t.Fatal(err, string(rest))
	}

	a.workers.Wait()
	if released.Load() != 1 {
		t.Fatal("cleanup ausente ou duplicado")
	}

	request(t, h, "runs/"+id+"/cancel", struct{}{}, 409)
	stream(t, url, "7", 204)
	final := request(t, h, "runs/"+id, nil, 200)
	if final["status"] != "CANCELLED" {
		t.Fatal(final)
	}
}
