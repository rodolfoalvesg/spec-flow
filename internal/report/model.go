package report

type Run struct {
	Failures     []Failure `json:"failures,omitempty"`
	ID           string    `json:"run_id"`
	Parent       string    `json:"parent_run_id,omitempty"`
	Status       string    `json:"status"`
	Code         string    `json:"error_code,omitempty"`
	Engine       string    `json:"engine_version"`
	Schema       string    `json:"schema_version"`
	Started      string    `json:"started_at"`
	Finished     string    `json:"finished_at"`
	ManifestHash string    `json:"manifest_sha256"`
	PlanHash     string    `json:"plan_hash"`
	Plan         []Node    `json:"plan"`
	Scenarios    []Step    `json:"scenarios"`
	Cleanup      []Step    `json:"cleanup"`
}

type Node struct {
	ID        string   `json:"id"`
	Method    string   `json:"method"`
	DependsOn []string `json:"depends_on,omitempty"`
	Cleanup   bool     `json:"cleanup,omitempty"`
}

type Step struct {
	ID         string      `json:"id"`
	Status     string      `json:"status"`
	Duration   int64       `json:"duration_ms"`
	HTTP       int         `json:"http_status,omitempty"`
	Assertions []Assertion `json:"assertions"`
}

type Assertion struct {
	Expected string `json:"expected,omitempty"`
	Observed string `json:"observed,omitempty"`
	Index    int    `json:"index"`
	Type     string `json:"type"`
	Status   string `json:"status"`
}
