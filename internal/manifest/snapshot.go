package manifest

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"

	"flowspec/internal/security"
)

func (m *Manifest) Snapshot(secret func(string) bool, pointers ...string) (string, error) {
	decoder := json.NewDecoder(bytes.NewReader(m.source))
	decoder.UseNumber()

	var value any
	if err := decoder.Decode(&value); err != nil {
		return "", err
	}

	data, err := json.Marshal(security.NewPolicy(secret, pointers).Redact(value))

	return string(data), err
}

func (m *Manifest) CanonicalHash() [32]byte { return sha256.Sum256(m.source) }
