package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"flowspec/internal/storage/sqlite"
)

var ErrHistory = errors.New("falha no histórico local")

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

func OpenHistory(ctx context.Context) (*sqlite.Store, error) {
	dir, err := stateDir()
	if err != nil {
		return nil, ErrHistory
	}

	store, err := sqlite.Open(ctx, filepath.Join(dir, "history.db"))
	if err != nil {
		return nil, ErrHistory
	}

	return store, nil
}
