package manifest

import "encoding/json"

type Manifest struct {
	source             []byte
	Version, Name      string
	Variables          map[string]any
	Requirements       []struct{ ID, Description string }
	Scenarios, Cleanup []Scenario
	Expansion          []Rule
	SHA256             [32]byte `json:"-"`
}

type Scenario struct {
	ID, Name     string
	DependsOn    []string `json:"depends_on"`
	Requirements []string
	Capture      map[string]string
	Request      struct {
		Method, Path string
		Headers      map[string]string
		Body         json.RawMessage
		TimeoutMS    int `json:"timeout_ms"`
	}

	Assertions []Assertion
}

type Assertion struct {
	Type, Pointer, Header, Expression string
	Value                             json.RawMessage
}

type Rule struct {
	ScenarioID     string `json:"scenario_id"`
	Kind, Pointer  string
	ExpectedStatus int `json:"expected_status"`
	Limit          json.Number
}
