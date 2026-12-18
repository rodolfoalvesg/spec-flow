package patterns

import (
	"slices"
	"strconv"
	"strings"

	"flowspec/internal/manifest"
	"flowspec/internal/variable"
)

var decodeToken = strings.NewReplacer("~1", "/", "~0", "~")

func replace(node any, tokens []string, rule manifest.Rule) (any, error) {
	if len(tokens) == 0 {
		return boundary(node, rule)
	}

	key := decodeToken.Replace(tokens[0])
	remove := len(tokens) == 1 && rule.Kind == "required" && rule.Limit == ""

	switch parent := node.(type) {
	case map[string]any:
		child, ok := parent[key]
		if !ok {
			return nil, variable.ErrPointer
		}

		if remove {
			delete(parent, key)
			return parent, nil
		}

		value, err := replace(child, tokens[1:], rule)
		if err != nil {
			return nil, err
		}

		parent[key] = value

		return parent, nil
	case []any:
		i, err := strconv.Atoi(key)
		if err != nil || i < 0 || i >= len(parent) || strconv.Itoa(i) != key {
			return nil, variable.ErrPointer
		}

		if remove {
			return slices.Delete(parent, i, i+1), nil
		}

		value, err := replace(parent[i], tokens[1:], rule)
		if err != nil {
			return nil, err
		}

		parent[i] = value

		return parent, nil
	default:
		return nil, variable.ErrPointer
	}
}
