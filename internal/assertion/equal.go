package assertion

import (
	"encoding/json"
	"math/big"

	"flowspec/internal/variable"
)

func equal(actual any, raw json.RawMessage) (bool, error) {
	expected, err := variable.DecodeJSON(raw)
	if err != nil {
		return false, err
	}

	return compare(actual, expected)
}

func compare(actual, expected any) (bool, error) {
	switch want := expected.(type) {
	case json.Number:
		got, ok := actual.(json.Number)
		if !ok {
			return false, nil
		}

		left, ok := new(big.Rat).SetString(string(got))
		right, valid := new(big.Rat).SetString(string(want))
		if !ok || !valid {
			return false, ErrInvalid
		}

		return left.Cmp(right) == 0, nil
	case []any:
		got, ok := actual.([]any)
		if !ok || len(got) != len(want) {
			return false, nil
		}

		for i, item := range want {
			if match, err := compare(got[i], item); !match || err != nil {
				return false, err
			}
		}
	case map[string]any:
		got, ok := actual.(map[string]any)
		if !ok || len(got) != len(want) {
			return false, nil
		}

		for key, item := range want {
			value, exists := got[key]
			if !exists {
				return false, nil
			}

			if match, err := compare(value, item); !match || err != nil {
				return false, err
			}
		}
	default:
		return actual == expected, nil
	}

	return true, nil
}
