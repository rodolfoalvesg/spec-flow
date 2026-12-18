package cli

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"time"

	"flowspec/internal/app"
	"flowspec/internal/report"
	"flowspec/internal/storage/sqlite"

	"github.com/spf13/cobra"
)

func historyError(err error) (int, error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return invalid, errors.New("execução não encontrada")
	case errors.Is(err, sqlite.ErrRunning):
		return invalid, err
	default:
		return technical, app.ErrHistory
	}
}

func exportCommand(code *int) *cobra.Command {
	var format string
	cmd := &cobra.Command{Use: "report RUN_ID", Short: "Exportar o resultado de uma execução", Args: cobra.ExactArgs(1)}
	cmd.Flags().StringVar(&format, "format", "json", "formato de saída: json ou junit")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if format != "json" && format != "junit" {
			return errors.New("use --format json ou junit")
		}

		store, err := app.OpenHistory(cmd.Context())
		if err != nil {
			*code = technical
			return err
		}

		defer store.Close()

		*code, err = export(cmd.Context(), store, args[0], format, cmd.OutOrStdout())

		return err
	}

	return cmd
}

func export(ctx context.Context, store *sqlite.Store, id, format string, w io.Writer) (int, error) {
	read, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	result, err := store.Report(read, id)
	if err != nil {
		return historyError(err)
	}

	switch format {
	case "json":
		err = json.NewEncoder(w).Encode(result)
	case "junit":
		err = report.WriteJUnit(w, result)
	}

	if err != nil {
		return technical, err
	}

	return success, nil
}
