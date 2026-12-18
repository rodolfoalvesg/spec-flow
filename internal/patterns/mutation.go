package patterns

import (
	"encoding/json"
	"errors"
	"math/big"
	"strings"
	"unicode/utf8"

	"flowspec/internal/manifest"
	"flowspec/internal/variable"
)

var ErrRule = errors.New("regra de expansão inválida")

func Mutate(body []byte, rule manifest.Rule) ([]byte, error) {
	value, err := variable.DecodeJSON(body)
	if err != nil {
		return nil, err
	}

	if rule.Pointer == "" {
		if rule.Kind == "required" && rule.Limit == "" {
			return nil, nil
		}

		value, err = boundary(value, rule)
	} else {
		if !strings.HasPrefix(rule.Pointer, "/") {
			return nil, variable.ErrPointer
		}

		value, err = replace(value, strings.Split(rule.Pointer[1:], "/"), rule)
	}

	if err != nil {
		return nil, err
	}

	return json.Marshal(value)
}

func boundary(value any, rule manifest.Rule) (any, error) {
	limit, ok := integer(rule.Limit)
	if !ok {
		return nil, ErrRule
	}

	switch rule.Kind {
	case "min_length", "max_length":
		s, ok := value.(string)
		if !ok || !limit.IsInt64() || limit.Sign() < 0 || limit.Int64() > 10000 {
			return nil, ErrRule
		}

		n := int(limit.Int64()) + 1
		if rule.Kind == "min_length" {
			n -= 2
		}

		if n < 0 || utf8.RuneCountInString(s) == n {
			return nil, ErrRule
		}

		return strings.Repeat("x", n), nil
	case "minimum", "maximum":
		number, ok := value.(json.Number)
		if !ok {
			return nil, ErrRule
		}

		original, ok := integer(number)
		if !ok {
			return nil, ErrRule
		}

		delta := int64(1)
		if rule.Kind == "minimum" {
			delta = -1
		}

		target := limit.Add(limit, big.NewInt(delta))
		if target.Cmp(original) == 0 {
			return nil, ErrRule
		}

		return json.Number(target.String()), nil
	default:
		return nil, ErrRule
	}
}

func integer(n json.Number) (*big.Int, bool) {
	if !json.Valid([]byte(n)) {
		return nil, false
	}

	v, ok := new(big.Rat).SetString(string(n))
	if !ok || !v.IsInt() {
		return nil, false
	}

	return v.Num(), true
}
