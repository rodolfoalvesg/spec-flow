package manifest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

const maxDepth = 128

var number = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]{1,4})?$`)

func decodeYAML(raw []byte) (any, error) {
	node, err := documentNode(raw)
	if err != nil {
		return nil, err
	}

	return convertNode(node, 0)
}

func documentNode(raw []byte) (*yaml.Node, error) {
	d := yaml.NewDecoder(bytes.NewReader(raw))

	var doc yaml.Node
	if err := d.Decode(&doc); err != nil {
		var line int
		fmt.Sscanf(err.Error(), "yaml: line %d:", &line)

		return nil, &ParseError{line, "YAML inválido ou vazio"}
	}

	if !errors.Is(d.Decode(new(yaml.Node)), io.EOF) {
		return nil, &ParseError{0, "esperado um único documento YAML"}
	}

	return doc.Content[0], nil
}

func convertNode(n *yaml.Node, depth int) (any, error) {
	if depth > maxDepth {
		return nil, &ParseError{n.Line, "profundidade excessiva"}
	}

	switch n.Kind {
	case yaml.MappingNode:
		if n.Tag == "!!map" {
			return convertMapping(n, depth)
		}

	case yaml.SequenceNode:
		if n.Tag == "!!seq" {
			return convertSequence(n, depth)
		}

	case yaml.ScalarNode:
		return convertScalar(n)
	}

	return nil, invalidNode(n)
}

func invalidNode(n *yaml.Node) error { return &ParseError{n.Line, "valor YAML incompatível com JSON"} }

func convertMapping(n *yaml.Node, depth int) (map[string]any, error) {
	obj := map[string]any{}

	for i := 0; i < len(n.Content); i += 2 {
		k := n.Content[i]
		if k.Kind != yaml.ScalarNode || k.Tag != "!!str" {
			return nil, &ParseError{k.Line, "chave deve ser string"}
		}

		if _, ok := obj[k.Value]; ok {
			return nil, &ParseError{k.Line, "chave duplicada"}
		}

		v, err := convertNode(n.Content[i+1], depth+1)
		if err != nil {
			return nil, err
		}

		obj[k.Value] = v
	}

	return obj, nil
}

func convertSequence(n *yaml.Node, depth int) ([]any, error) {
	arr := make([]any, len(n.Content))

	for i, c := range n.Content {
		v, err := convertNode(c, depth+1)
		if err != nil {
			return nil, err
		}

		arr[i] = v
	}

	return arr, nil
}

func convertScalar(n *yaml.Node) (any, error) {
	switch n.Tag {
	case "!!str":
		return n.Value, nil
	case "!!null":
		if n.Value != "" && n.Value != "~" && !strings.EqualFold(n.Value, "null") {
			return nil, invalidNode(n)
		}

		return nil, nil
	case "!!bool":
		if !strings.EqualFold(n.Value, "true") && !strings.EqualFold(n.Value, "false") {
			return nil, invalidNode(n)
		}

		return strings.EqualFold(n.Value, "true"), nil
	case "!!int", "!!float":
		if number.MatchString(n.Value) {
			return json.Number(n.Value), nil
		}
	}

	return nil, invalidNode(n)
}
