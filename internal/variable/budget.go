package variable

import (
	"encoding/json"
	"errors"
)

const (
	maxExpansion  = 1 << 20
	maxCaptures   = 8 << 20
	maxReferences = 128
)

var ErrLimit = errors.New("limite de expansão de variáveis excedido")

type budget int

func (b *budget) charge(value any) error {
	var size int

	switch v := value.(type) {
	case string:
		size = len(v)
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return ErrLimit
		}

		size = len(encoded)
	}

	if size > int(*b) {
		return ErrLimit
	}

	*b -= budget(size)

	return nil
}

func (b *budget) bound(get lookup) lookup {
	return func(namespace, key string) (any, error) {
		value, err := get(namespace, key)
		if err != nil {
			return nil, err
		}

		if err := b.charge(value); err != nil {
			return nil, err
		}

		return value, nil
	}
}
