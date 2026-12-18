package cli

import (
	"errors"

	"flowspec/internal/environment"
	"flowspec/internal/server"

	"github.com/spf13/cobra"
)

func startCommand(code *int) *cobra.Command {
	var port int
	var path string
	cmd := &cobra.Command{Use: "start", Short: "Abrir servidor local do FlowSpec", Args: cobra.NoArgs}
	cmd.Flags().IntVar(&port, "port", 9090, "porta em 127.0.0.1")
	cmd.Flags().StringVar(&path, "env", "", "perfil autorizado no terminal")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		var profile *environment.Profile

		if path != "" {
			p, err := environment.Load(path)
			if err != nil {
				return err
			}

			profile = &p
		}

		if port < 1 || port > 65535 {
			return errors.New("porta inválida")
		}

		if err := server.Start(cmd.Context(), port, profile, cmd.OutOrStdout()); err != nil {
			*code = technical
			return err
		}

		return nil
	}

	return cmd
}
