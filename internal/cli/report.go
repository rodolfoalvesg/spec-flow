package cli

import (
	"fmt"
	"io"
	"strings"

	"flowspec/internal/runner"
)

type outcome struct {
	ID     string        `json:"id"`
	Status runner.Status `json:"status"`
	Reason string        `json:"reason,omitempty"`
}

type summary struct {
	RunID     string        `json:"run_id"`
	Status    runner.Status `json:"status"`
	Scenarios []outcome     `json:"scenarios"`
	Cleanup   []outcome     `json:"cleanup"`
}

func report(w io.Writer, format, id string, result runner.Result) error {
	var b strings.Builder
	data := summary{RunID: id, Status: result.Status}

	data.Scenarios = outcomes(&b, result.Scenarios, "")
	data.Cleanup = outcomes(&b, result.Cleanup, "cleanup ")
	fmt.Fprintf(&b, "Resultado %s • %s\n", result.Status, id)

	return output(w, format, data, b.String())
}

func outcomes(b *strings.Builder, steps []runner.Step, prefix string) []outcome {
	items := make([]outcome, 0, len(steps))

	for _, s := range steps {
		items = append(items, outcome{ID: s.ID, Status: s.Status, Reason: s.Reason})

		fmt.Fprintf(b, "%-10s %s%s", s.Status, prefix, s.ID)
		if s.Reason != "" {
			fmt.Fprintf(b, " — %s", s.Reason)
		}

		b.WriteByte('\n')
	}

	return items
}
