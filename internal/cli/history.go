package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"flowspec/internal/storage/sqlite"

	"github.com/spf13/cobra"
)

var errHistory = errors.New("falha no histórico local")

func stateDir() (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		dir = filepath.Join(home, ".local", "state")
	}

	return filepath.Join(dir, "flowspec"), nil
}

func openHistory(ctx context.Context) (*sqlite.Store, error) {
	dir, err := stateDir()
	if err != nil {
		return nil, errHistory
	}

	store, err := sqlite.Open(ctx, filepath.Join(dir, "history.db"))
	if err != nil {
		return nil, errHistory
	}

	return store, nil
}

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

	store, err := openHistory(ctx)
	if err != nil {
		return nil, err
	}

	defer store.Close()

	if release, err := lock(); err == nil {
		defer release()

		if err := store.Recover(ctx); err != nil {
			return nil, errHistory
		}
	}

	if prune {
		if err := store.Prune(ctx); err != nil {
			return nil, errHistory
		}
	}

	rows, err := store.List(ctx)
	if err != nil {
		return nil, errHistory
	}

	return rows, nil
}
