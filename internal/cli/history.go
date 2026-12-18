package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"flowspec/internal/app"
	"flowspec/internal/storage/sqlite"

	"github.com/spf13/cobra"
)

func historyCommand(code *int) *cobra.Command {
	var format string
	var prune bool
	cmd := &cobra.Command{Use: "history", Short: "Consultar execuções locais", Args: cobra.NoArgs}
	cmd.Flags().StringVar(&format, "report", "text", "formato de saída: text ou json")
	cmd.Flags().BoolVar(&prune, "prune", false, "aplicar retenção de 30 dias e 1000 execuções")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if format != "json" && format != "text" {
			return errors.New("use --report text ou json")
		}

		*code = technical
		rows, err := historyRows(cmd.Context(), prune)
		if err != nil {
			return err
		}

		var text strings.Builder
		for _, row := range rows {
			fmt.Fprintf(&text, "%s  %s  %-10s %s\n", row.Started, row.ID, row.Status, row.Code)
		}

		*code = success

		return output(cmd.OutOrStdout(), format, rows, text.String())
	}

	return cmd
}

func historyRows(ctx context.Context, prune bool) ([]sqlite.Entry, error) {

	store, err := app.OpenHistory(ctx)
	if err != nil {
		return nil, err
	}

	defer store.Close()

	if release, err := app.Lock(); err == nil {
		defer release()

		if err := store.Recover(ctx); err != nil {
			return nil, app.ErrHistory
		}
	}

	if prune {
		if err := store.Prune(ctx); err != nil {
			return nil, app.ErrHistory
		}
	}

	rows, err := store.List(ctx)
	if err != nil {
		return nil, app.ErrHistory
	}

	return rows, nil
}
