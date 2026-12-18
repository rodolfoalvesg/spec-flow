package runner

import (
	"time"

	"flowspec/internal/assertion"
	"flowspec/internal/planner"
)

type Status string

const (
	Running   Status = "RUNNING"
	Passed    Status = "PASSED"
	Failed    Status = "FAILED"
	Error     Status = "ERROR"
	Blocked   Status = "BLOCKED"
	Cancelled Status = "CANCELLED"
	Skipped   Status = "SKIPPED"
)

type Step struct {
	HTTPStatus int
	Duration   time.Duration
	Origin     *planner.Origin
	ID         string
	Status     Status
	Reason     string
	Assertions []assertion.Result
}

type Result struct {
	Status    Status
	Scenarios []Step
	Cleanup   []Step
}

func (r *Result) summarize(cancelled bool) {
	r.Status = Passed

	for _, step := range r.Scenarios {
		switch step.Status {
		case Error:
			r.Status = Error
			return
		case Failed, Blocked:
			r.Status = Failed
		case Cancelled:
			cancelled = true
		}
	}

	for _, step := range r.Cleanup {
		if step.Status != Passed && step.Status != Skipped {
			r.Status = Error
			return
		}
	}

	if cancelled {
		r.Status = Cancelled
	}
}
