package variable

import (
	"errors"
	"maps"
	"strconv"
	"strings"
)

var (
	ErrJSON    = errors.New("JSON inválido")
	ErrPointer = errors.New("JSON Pointer inválido ou ausente")
)

func (c *Context) Capture(rules map[string]string, body []byte) error {
	if len(rules) == 0 {
		return nil
	}

	root, err := DecodeJSON(body)
	if err != nil {
		return err
	}

	remaining := c.captureBudget
	pending := make(map[string]any, len(rules))

	for name, pointer := range rules {
		if _, exists := c.values[name]; exists {
			return ErrTemplate
		}

		value, err := Pointer(root, pointer)
		if err != nil {
			return err
		}

		if err := remaining.charge(value); err != nil {
			return err
		}

		pending[name] = value
	}

	c.captureBudget = remaining
	maps.Copy(c.values, pending)

	return nil
}

var unescape = strings.NewReplacer("~1", "/", "~0", "~")

func Pointer(value any, pointer string) (any, error) {
	if pointer == "" {
		return value, nil
	}

	if !strings.HasPrefix(pointer, "/") {
		return nil, ErrPointer
	}

	for raw := range strings.SplitSeq(pointer[1:], "/") {
		key := unescape.Replace(raw)

		switch node := value.(type) {
		case map[string]any:
			item, ok := node[key]
			if !ok {
				return nil, ErrPointer
			}

			value = item
		case []any:
			i, err := strconv.Atoi(key)
			if err != nil || i < 0 || i >= len(node) || strconv.Itoa(i) != key {
				return nil, ErrPointer
			}

			value = node[i]
		default:
			return nil, ErrPointer
		}
	}

	return value, nil
}
