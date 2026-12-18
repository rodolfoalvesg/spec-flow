package cli

import (
	"fmt"
	"io"
	"strings"

	"flowspec/internal/runner"
)

func writeText(w io.Writer, id string, result runner.Result) error {
	var b strings.Builder

	writeSteps(&b, result.Scenarios, "")
	writeSteps(&b, result.Cleanup, "cleanup ")
	fmt.Fprintf(&b, "Resultado %s • %s\n", result.Status, id)

	_, err := io.WriteString(w, b.String())

	return err
}

func writeSteps(b *strings.Builder, steps []runner.Step, prefix string) {
	for _, s := range steps {
		fmt.Fprintf(b, "%-10s %s%s", s.Status, prefix, s.ID)

		if s.Reason != "" {
			fmt.Fprintf(b, " — %s", s.Reason)
		}

		b.WriteByte('\n')
	}
}
