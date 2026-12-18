package server

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBrowserBoundary(t *testing.T) {
	a, h := setup(t)

	for _, tc := range []struct {
		header, value string
		want          int
	}{
		{"Origin", "http://other", 403},
		{"X-FlowSpec-Token", "second", 401},
		{"Sec-Fetch-Site", "cross-site", 403},
		{"Content-Type", "text/plain", 415},
	} {
		r := httptest.NewRequest("POST", "http://"+host+"/api/v1/plans", strings.NewReader("{}"))
		r.Header.Set("Origin", "http://"+host)
		r.Header.Set("X-FlowSpec-Token", "session")
		r.Header.Add(tc.header, tc.value)

		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		if w.Code != tc.want || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal(tc.header, w.Code)
		}
	}

	r := httptest.NewRequest("GET", "http://"+host+"/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") || w.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal(w.Header())
	}

	for range cap(a.slots) {
		a.slots <- struct{}{}
	}

	request(t, h, "plans", struct{}{}, 429)
}

func TestManifestRedaction(t *testing.T) {
	_, h := setup(t)

	profile := "name: local\nbase_url: http://localhost\nredact_pointers: ['/scenarios/0/request/body/contact']"
	request(t, h, "environments", document{YAML: profile}, 201)

	raw := strings.Replace(manifestYAML, "path: /users", "path: /users, body: {contact: sensitive-value, name: visible}", 1)
	raw = strings.Replace(raw, "type: status, value: 201", "type: header_equals, header: Authorization, value: sensitive-value", 1)

	imported := request(t, h, "manifests", document{YAML: raw}, 201)
	result := request(t, h, "manifests/"+imported["id"].(string), nil, 200)
	step := result["scenarios"].([]any)[0].(map[string]any)
	body := step["request"].(map[string]any)["body"].(map[string]any)
	if body["contact"] != "[REDACTED]" || body["name"] != "visible" {
		t.Fatal("campo incorreto")
	}
}
