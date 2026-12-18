package manifest

import (
	"errors"
	"strings"
	"sync"

	"flowspec/schemas"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

var schema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	const url = "urn:flowspec:manifest"

	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(schemas.Manifest))
	if err != nil {
		return nil, err
	}

	c := jsonschema.NewCompiler()
	if err = c.AddResource(url, doc); err != nil {
		return nil, err
	}

	return c.Compile(url)
})

func validateSchema(value any, node *yaml.Node) error {
	s, err := schema()
	if err != nil {
		return err
	}

	err = s.Validate(value)
	var v *jsonschema.ValidationError
	if !errors.As(err, &v) {
		return err
	}

	for len(v.Causes) > 0 {
		v = v.Causes[0]
	}

	return &ParseError{Line: sourceLine(node, v.InstanceLocation), Reason: "manifesto inválido em /" + strings.Join(v.InstanceLocation, "/")}
}
