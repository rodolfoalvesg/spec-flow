package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"flowspec/internal/app"
)

func previewPlan(p *app.Prepared, w io.Writer, opts options) error {
	plan := p.Summary(opts.expand)
	var b strings.Builder
	fmt.Fprintf(&b, "Destino %s • até %d requisições • %d casos gerados\n", plan.Target, plan.Requests, plan.Generated)

	for i, s := range plan.Steps {
		fmt.Fprintf(&b, "%2d  %-7s %s", i+1, s.Method, s.ID)

		if s.Source != "" {
			fmt.Fprintf(&b, " (%s de %s)", s.Mutation, s.Source)
		}

		if len(s.DependsOn) > 0 {
			fmt.Fprintf(&b, " ← %s", strings.Join(s.DependsOn, ", "))
		}

		if s.Cleanup {
			b.WriteString(" [cleanup]")
		}

		b.WriteByte('\n')
	}

	if plan.Write {
		b.WriteString("Escrita prevista. Para executar, use --confirm-write.\n")
	}

	return output(w, opts.report, plan, b.String())
}

func output(w io.Writer, format string, value any, text string) error {
	if format == "json" {
		return json.NewEncoder(w).Encode(value)
	}

	_, err := io.WriteString(w, text)

	return err
}
