package manifest

import (
	"errors"
	"strings"
	"testing"
)

func TestDuplicateKeyLine(t *testing.T) {
	_, err := decodeYAML([]byte("body:\n  id: 1\n  id: 2"))
	var e *ParseError
	if !errors.As(err, &e) || e.Line != 3 {
		t.Fatalf("esperado erro na linha 3, recebido %v", err)
	}
}

func TestDepthLimit(t *testing.T) {
	nested := func(depth int) []byte {
		return []byte(strings.Repeat("[", depth) + "null" + strings.Repeat("]", depth))
	}

	if _, err := decodeYAML(nested(maxDepth)); err != nil {
		t.Fatal(err)
	}

	if _, err := decodeYAML(nested(maxDepth + 1)); err == nil {
		t.Fatal("profundidade excessiva aceita")
	}
}
