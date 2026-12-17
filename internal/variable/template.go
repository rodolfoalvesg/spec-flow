package variable

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	ErrTemplate = errors.New("template inválido")
	ErrMissing  = errors.New("variável indisponível")
	ErrSecret   = errors.New("segredo não autorizado ou ausente")
	token       = regexp.MustCompile(`^\$\{(vars|env|gen)\.([A-Za-z][A-Za-z0-9_-]{0,63})\}`)
)

type lookup func(namespace, name string) (any, error)

type mode int

const (
	typed mode = iota
	text
	path
)

func render(input string, kind mode, get lookup) (any, error) {
	var out strings.Builder
	query := false
	rest := input

	for {
		prefix, suffix, ok := strings.Cut(rest, "${")
		out.WriteString(prefix)
		if !ok {
			return out.String(), nil
		}

		query = query || strings.Contains(prefix, "?")
		match := token.FindStringSubmatch(rest[len(prefix):])
		if match == nil {
			return nil, ErrTemplate
		}

		value, err := get(match[1], match[2])
		if err != nil {
			return nil, err
		}

		if kind == typed && match[0] == input {
			return value, nil
		}

		part, err := scalar(value)
		if err != nil {
			return nil, err
		}

		if kind == path {
			if query {
				part = url.QueryEscape(part)
			} else {
				part = url.PathEscape(part)
			}
		}

		out.WriteString(part)
		rest = suffix[len(match[0])-2:]
	}
}

func scalar(value any) (string, error) {
	switch value.(type) {
	case string, json.Number, bool, float64, int:
		return fmt.Sprint(value), nil
	case nil:
		return "null", nil
	default:
		return "", ErrTemplate
	}
}

func transform(value any, get lookup) (any, error) {
	switch v := value.(type) {
	case string:
		return render(v, typed, get)
	case []any:
		items := make([]any, len(v))

		for i, item := range v {
			result, err := transform(item, get)
			if err != nil {
				return nil, err
			}

			items[i] = result
		}

		return items, nil
	case map[string]any:
		fields := make(map[string]any, len(v))

		for key, item := range v {
			result, err := transform(item, get)
			if err != nil {
				return nil, err
			}

			fields[key] = result
		}

		return fields, nil
	default:
		return value, nil
	}
}
