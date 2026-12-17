package manifest

import "testing"

func TestNamesAcrossCleanup(t *testing.T) {
	m := Manifest{
		Scenarios: []Scenario{{ID: "read", Capture: map[string]string{"user": "/id"}}},
		Cleanup:   []Scenario{{ID: "Read", Capture: map[string]string{"User": "/id"}}},
	}

	if err := m.validateNames(); err != nil {
		t.Fatal(err)
	}

	m.Cleanup[0].ID = "read"
	if err := m.validateNames(); err == nil {
		t.Fatal("ID repetido no cleanup")
	}

	m.Cleanup[0].ID = "delete"
	m.Cleanup[0].Capture = m.Scenarios[0].Capture
	if err := m.validateNames(); err == nil {
		t.Fatal("captura repetida no cleanup")
	}
}
