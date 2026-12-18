package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"flowspec/internal/environment"
	httpexecutor "flowspec/internal/executor/http"
	"flowspec/internal/manifest"
	"flowspec/internal/storage/sqlite"

	"github.com/spf13/cobra"
)

type savedEnvironment struct {
	SourceHash  string `json:"source_hash"`
	Target      string `json:"target"`
	Disposable  bool   `json:"disposable"`
	Loopback    bool   `json:"allow_loopback"`
	Private     bool   `json:"allow_private"`
	Reusable    bool   `json:"reusable"`
	GeneratorID string `json:"generator_id"`
}

func replayCommand(code *int) *cobra.Command {
	var opts options
	var exact bool
	cmd := &cobra.Command{Use: "replay RUN_ID", Short: "Recompilar o manifesto salvo e executar novamente", Args: cobra.ExactArgs(1)}
	cmd.Flags().StringVar(&opts.env, "env", "", "perfil YAML do ambiente")
	cmd.Flags().StringVar(&opts.report, "report", "text", "formato de saída: text, json ou junit")
	cmd.Flags().BoolVar(&opts.confirm, "confirm-write", false, "autorizar requisições de escrita")
	cmd.Flags().BoolVar(&exact, "exact-inputs", false, "repetir geradores em ambiente descartável")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if !validReport(opts.report) {
			return errors.New("use --report text, json ou junit")
		}

		source, err := loadSource(cmd.Context(), args[0])
		if err != nil {
			*code, err = historyError(err)
			return err
		}

		p, err := prepareReplay(source, opts, exact)
		if err != nil {
			return err
		}

		*code, err = p.run(cmd.Context(), opts, cmd.OutOrStdout())

		return err
	}

	return cmd
}

func loadSource(ctx context.Context, id string) (sqlite.ReplaySource, error) {
	store, err := openHistory(ctx)
	if err != nil {
		return sqlite.ReplaySource{}, err
	}

	defer store.Close()

	return store.ReplaySource(ctx, id)
}

func prepareReplay(source sqlite.ReplaySource, opts options, exact bool) (*prepared, error) {
	if strings.Contains(source.Content, "[REDACTED]") {
		return nil, errors.New("snapshot incompleto após sanitização; execute o manifesto original com run")
	}

	m, err := manifest.Parse(strings.NewReader(source.Content))
	if err != nil {
		return nil, errors.New("manifesto salvo inválido")
	}

	hash, err := hex.DecodeString(source.ManifestHash)
	if err != nil || len(hash) != len(m.SHA256) {
		return nil, errHistory
	}

	copy(m.SHA256[:], hash)

	var saved savedEnvironment
	if err := json.Unmarshal([]byte(source.Environment), &saved); err != nil {
		return nil, errHistory
	}

	if saved.SourceHash != "" && saved.SourceHash != fmt.Sprintf("%x", sha256.Sum256([]byte(source.Content))) {
		return nil, errors.New("snapshot divergente do manifesto original")
	}

	p := newPrepared(m)
	p.parent = source.ID

	if opts.env != "" {
		p.profile, err = environment.Load(opts.env)
		if err != nil {
			return nil, err
		}
	} else {
		if !saved.Reusable {
			return nil, errors.New("informe --env para restaurar o perfil sem reutilizar credenciais")
		}

		if _, _, err := httpexecutor.ParseTarget(saved.Target); err != nil {
			return nil, err
		}

		p.profile = environment.Profile{BaseURL: saved.Target, Disposable: saved.Disposable, AllowLoopback: saved.Loopback, AllowPrivate: saved.Private}
	}

	if exact {
		if !p.profile.Disposable {
			return nil, errors.New("--exact-inputs exige um ambiente descartável")
		}

		p.seed, p.generatorID = source.Seed, saved.GeneratorID
		if p.generatorID == "" {
			p.generatorID = source.ID
		}
	}

	return p.compile()
}
