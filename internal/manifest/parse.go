package manifest

import (
	"crypto/sha256"
	"io"
)

const MaxBytes = 1 << 20

// Parse validates one manifest and hashes its original bytes.
func Parse(r io.Reader) (*Manifest, error) {
	raw, err := readSource(r)
	if err != nil {
		return nil, err
	}

	value, err := decodeYAML(raw)
	if err != nil {
		return nil, err
	}

	if err := validateSchema(value); err != nil {
		return nil, err
	}

	m, err := decodeManifest(value)
	if err != nil {
		return nil, err
	}

	if err := m.validateNames(); err != nil {
		return nil, err
	}

	m.SHA256 = sha256.Sum256(raw)

	return m, nil
}

func readSource(r io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, err
	}

	if len(raw) > MaxBytes {
		return nil, &ParseError{0, "manifesto excede 1 MiB"}
	}

	return raw, nil
}
