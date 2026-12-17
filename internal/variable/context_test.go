package variable

import (
	"errors"
	"testing"

	"flowspec/internal/manifest"
)

func TestResolve(t *testing.T) {
	c, err := New(nil, map[string]string{"TOKEN": "ok"}, "", "")
	if err != nil {
		t.Fatal(err)
	}

	err = c.Capture(map[string]string{"id": "/a~1b/~0/0", "data": "/data", "name": "/name"}, []byte(`{"a/b":{"~":[9007199254740993]},"data":[null,"${env.TOKEN}"],"name":"a/b &c"}`))
	if err != nil {
		t.Fatal(err)
	}

	var s manifest.Scenario
	s.Request.Path = "/${vars.name}?q=${vars.name}"
	s.Request.Headers = map[string]string{"Authorization": "Bearer ${env.TOKEN}"}
	s.Request.Body = []byte(`["${vars.id}","${vars.data}"]`)

	r, err := c.Resolve(s)
	if err != nil {
		t.Fatal(err)
	}

	if r.Request.Path != "/a%2Fb%20&c?q=a%2Fb+%26c" || r.Request.Headers["Authorization"] != "Bearer ok" {
		t.Fatal("interpolação incorreta")
	}

	if string(r.Request.Body) != `[9007199254740993,[null,"${env.TOKEN}"]]` {
		t.Fatalf("corpo: %s", r.Request.Body)
	}

	if s.Request.Headers["Authorization"] == r.Request.Headers["Authorization"] {
		t.Fatal("manifesto modificado")
	}
}

func TestCaptureAtomic(t *testing.T) {
	c, _ := New(nil, nil, "", "")
	err := c.Capture(map[string]string{"a": "/a", "b": "/b"}, []byte(`{"a":null}`))
	if !errors.Is(err, ErrPointer) {
		t.Fatal(err)
	}

	if _, ok := c.values["a"]; ok {
		t.Fatal("captura parcial")
	}
}

func TestGenerators(t *testing.T) {
	vars := map[string]any{"email": "${gen.email}", "copy": "${vars.email}", "id": "${gen.uuid}"}
	a, err := New(vars, nil, "seed", "1")
	if err != nil {
		t.Fatal(err)
	}

	b, _ := New(vars, nil, "seed", "1")
	c, _ := New(vars, nil, "seed", "2")

	if a.values["email"] != a.values["copy"] || a.values["email"] != b.values["email"] || a.values["id"] == c.values["id"] {
		t.Fatal("geração inconsistente")
	}
}

func TestInvalidTemplates(t *testing.T) {
	for _, v := range []string{"${env.UNKNOWN}", "${vars.a}", "${gen.secret}", "${broken"} {
		if _, err := New(map[string]any{"a": v}, nil, "", ""); err == nil {
			t.Errorf("aceito: %s", v)
		}
	}
}
