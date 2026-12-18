package runner

import (
	"context"
	"errors"
	"testing"

	"flowspec/internal/engine"
)

func TestExpansionRequiresAuthorization(t *testing.T) {
	isolated := func(context.Context, string, engine.ResolvedRequest) (engine.Observation, error) {
		t.Fatal("execução indevida")
		return engine.Observation{}, nil
	}

	for _, options := range []ExpansionOptions{
		{Enabled: true, Disposable: true},
		{Enabled: true, ExecuteIsolated: isolated},
		{Disposable: true, ExecuteIsolated: isolated},
	} {
		_, err := RunExpanded(t.Context(), nil, nil, nil, options)
		if !errors.Is(err, ErrExpansionDenied) {
			t.Fatal(err)
		}
	}
}
