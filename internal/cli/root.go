package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"flowspec/internal/version"

	"github.com/spf13/cobra"
)

const (
	success   = 0
	failed    = 1
	invalid   = 2
	technical = 3
	cancelled = 130
)

type options struct {
	env, report     string
	confirm, expand bool
}

func Execute(ctx context.Context, args []string, out, stderr io.Writer) int {
	root := &cobra.Command{Use: "flowspec", Version: version.Current, Short: "Valida, planeja e executa cenários HTTP", SilenceErrors: true, SilenceUsage: true}
	root.SetArgs(args)
	root.SetOut(out)
	root.SetErr(stderr)
	root.CompletionOptions.DisableDefaultCmd = true

	code := success
	root.AddCommand(
		startCommand(&code),
		historyCommand(&code),
		exportCommand(&code),
		replayCommand(&code),
		command("validate", "Validar o manifesto", &code),
		command("plan", "Visualizar o plano sem enviar requisições", &code),
		command("run", "Executar o plano", &code),
	)

	if len(args) == 0 {
		root.Help()
		return invalid
	}

	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(stderr, err)

		if code == success {
			return invalid
		}
	}

	return code
}

func command(name, description string, code *int) *cobra.Command {
	var opts options
	cmd := &cobra.Command{Use: name + " MANIFESTO", Short: description, Args: cobra.ExactArgs(1)}

	cmd.Flags().StringVar(&opts.env, "env", "", "perfil YAML do ambiente")
	formats := "text ou json"
	if name == "run" {
		formats = "text, json ou junit"
	}

	cmd.Flags().StringVar(&opts.report, "report", "text", "formato de saída: "+formats)

	if name == "run" {
		cmd.Flags().BoolVar(&opts.confirm, "confirm-write", false, "autorizar requisições de escrita")
	}

	if name == "plan" {
		cmd.Flags().BoolVar(&opts.expand, "expand", false, "incluir casos gerados na previsão")
	}

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if !validReport(opts.report) || opts.report == "junit" && name != "run" {
			return errors.New("use --report " + formats)
		}

		if name != "validate" && opts.env == "" {
			return errors.New("informe --env")
		}

		p, err := prepare(args[0], opts)
		if err != nil {
			return err
		}

		if name == "run" {
			*code, err = runPlan(p, cmd.Context(), opts, cmd.OutOrStdout())
			return err
		}

		if name == "validate" {
			return output(cmd.OutOrStdout(), opts.report, map[string]bool{"valid": true}, "Manifesto válido\n")
		}

		return previewPlan(p, cmd.OutOrStdout(), opts)
	}

	return cmd
}

func validReport(format string) bool {
	return format == "text" || format == "json" || format == "junit"
}
