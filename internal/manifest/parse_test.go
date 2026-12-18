package manifest

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestUsers(t *testing.T) {
	raw, err := os.ReadFile("../../examples/users.yaml")
	if err != nil {
		t.Fatal(err)
	}

	m, err := Parse(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}

	if m.SHA256 != sha256.Sum256(raw) || len(m.Scenarios) != 5 || m.Cleanup[0].ID != "delete" || m.Expansion[1].Limit != "3" || m.Scenarios[1].DependsOn[0] != "create" {
		t.Fatal("manifesto incompleto")
	}
}

const valid = `version: '1.0'
name: Test
scenarios:
- id: read
  name: Read
  request: {method: GET, path: '/users?q=test'}
  assertions: [{type: status, value: 200}]
`

func TestPrecision(t *testing.T) {
	const num = "123456789012345678.123456789"
	m, err := Parse(strings.NewReader(valid + "variables: {amount: " + num + "}"))
	if err != nil {
		t.Fatal(err)
	}

	if m.Variables["amount"] != json.Number(num) {
		t.Fatal("perda de precisão")
	}
}

func TestInvalid(t *testing.T) {
	replace := func(a, b string) string { return strings.Replace(valid, a, b, 1) }

	for name, input := range map[string]string{
		"badBool": valid + "variables: {x: !!bool invalid}",
		"empty":   "", "size": valid + strings.Repeat(" ", MaxBytes),
		"duplicate": valid + "name: again", "alias": valid + "variables: {a: &a 1, b: *a}",
		"tag": valid + "variables: {a: !custom abc}", "documents": valid + "---\n{}",
		"unknown": valid + "base_url: http://localhost", "version": replace("'1.0'", "1.0"),
		"id":   valid + "requirements: [{id: read, description: test}]",
		"path": replace("/users", "//host"), "fragment": replace("/users", "/users#bad"),
		"status": replace("200", "600"), "type": replace("200", "'200'"),
		"nested":  replace("GET", "GET, extra: true"),
		"capture": valid + "  capture: {x: /id}\nvariables: {x: 1}",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(input))
			var e *ParseError
			if !errors.As(err, &e) {
				t.Fatalf("esperado ParseError, recebido %v", err)
			}
		})
	}
}

func TestSchemaLine(t *testing.T) {
	_, err := Parse(strings.NewReader(strings.Replace(valid, "method: GET", "method: INVALID", 1)))
	var diagnostic *ParseError

	if !errors.As(err, &diagnostic) || diagnostic.Line != 6 {
		t.Fatalf("linha esperada 6, recebido %v", err)
	}
}
