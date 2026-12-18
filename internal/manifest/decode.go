package manifest

import (
	"bytes"
	"encoding/json"
)

func decodeManifest(value any) (*Manifest, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	var m Manifest
	if err = dec.Decode(&m); err != nil {
		return nil, err
	}

	m.source = data

	return &m, nil
}
