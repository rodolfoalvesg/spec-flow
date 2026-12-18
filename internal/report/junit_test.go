package report

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"
)

func TestJUnit(t *testing.T) {
	run := Run{Status: "ERROR", Scenarios: []Step{
		{ID: "create", Status: "FAILED", HTTP: 422, Duration: 120, Assertions: []Assertion{{Type: "status", Status: "FAILED"}}},
		{ID: "read", Status: "BLOCKED"},
		{ID: "other", Status: "PASSED"},
	}, Cleanup: []Step{{ID: "remove", Status: "ERROR", Duration: 3}, {ID: "skip", Status: "SKIPPED"}}}
	var out bytes.Buffer

	if err := WriteJUnit(&out, run); err != nil {
		t.Fatal(err)
	}

	var parsed suite
	if err := xml.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatal(err)
	}

	if parsed.Tests != 5 || parsed.Failures != 1 || parsed.Errors != 1 || parsed.Skipped != 2 || parsed.Time != "0.123" || !strings.Contains(out.String(), "HTTP 422") {
		t.Fatal(out.String())
	}
}
