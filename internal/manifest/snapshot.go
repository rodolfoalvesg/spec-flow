package manifest

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"regexp"
	"strings"
)

func (m *Manifest) Snapshot(secret func(string) bool) (string, error) {
	decoder := json.NewDecoder(bytes.NewReader(m.source))
	decoder.UseNumber()

	var value any
	if err := decoder.Decode(&value); err != nil {
		return "", err
	}

	data, err := json.Marshal(redact(value, secret))

	return string(data), err
}

var secretReference = regexp.MustCompile(`^(?:Bearer |Basic )?\$\{env\.[A-Za-z][A-Za-z0-9_-]{0,63}\}$`)

func redact(value any, secret func(string) bool) any {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			if secret(key) {
				delete(v, key)
				continue
			}

			if sensitiveKey(key) && !secretReference.MatchString(asString(item)) {
				v[key] = "[REDACTED]"
				continue
			}

			if key == "path" && strings.Contains(asString(item), "?") {
				path, _, _ := strings.Cut(asString(item), "?")
				item = path + "?[REDACTED]"
			}

			v[key] = redact(item, secret)
		}
	case []any:
		for i, item := range v {
			v[i] = redact(item, secret)
		}
	case string:
		if secret(v) {
			return "[REDACTED]"
		}
	}

	return value
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func sensitiveKey(key string) bool {
	switch strings.ToLower(strings.ReplaceAll(key, "_", "-")) {
	case "authorization", "proxy-authorization", "cookie", "set-cookie", "api-key", "x-api-key", "apikey", "password", "secret", "token", "access-token", "refresh-token", "x-auth-token", "x-token", "client-secret":
		return true
	}

	return false
}

func (m *Manifest) CanonicalHash() [32]byte { return sha256.Sum256(m.source) }
