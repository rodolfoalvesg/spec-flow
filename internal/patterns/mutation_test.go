package patterns

import (
	"encoding/json"
	"testing"

	"flowspec/internal/manifest"
)

func TestMutate(t *testing.T) {
	const body = `{"a/b":[{"~":"Maria"},null],"id":9007199254740993}`

	for _, tc := range []struct{ kind, path, limit, want string }{
		{"required", "/a~1b/0/~0", "", `{"a/b":[{},null],"id":9007199254740993}`},
		{"required", "/a~1b/1", "", `{"a/b":[{"~":"Maria"}],"id":9007199254740993}`},
		{"min_length", "/a~1b/0/~0", "1", `{"a/b":[{"~":""},null],"id":9007199254740993}`},
		{"max_length", "/a~1b/0/~0", "0", `{"a/b":[{"~":"x"},null],"id":9007199254740993}`},
		{"minimum", "/id", "-3", `{"a/b":[{"~":"Maria"},null],"id":-4}`},
		{"maximum", "/id", "9223372036854775807", `{"a/b":[{"~":"Maria"},null],"id":9223372036854775808}`},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			got, err := Mutate([]byte(body), manifest.Rule{Kind: tc.kind, Pointer: tc.path, Limit: json.Number(tc.limit)})
			if err != nil || string(got) != tc.want {
				t.Fatalf("recebido %s, erro %v", got, err)
			}
		})
	}
}

func TestInvalidMutation(t *testing.T) {
	for _, rule := range []manifest.Rule{
		{Kind: "required", Pointer: "/absent"},
		{Kind: "minimum", Pointer: "/name", Limit: "2"},
		{Kind: "max_length", Pointer: "/count", Limit: "2"},
		{Kind: "min_length", Pointer: "/name", Limit: "0"},
		{Kind: "maximum", Pointer: "/count", Limit: "0.5"},
	} {
		if _, err := Mutate([]byte(`{"name":"abc","count":2}`), rule); err == nil {
			t.Fatalf("regra aceita: %+v", rule)
		}
	}
}
