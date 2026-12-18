package security

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

const Mask = "[REDACTED]"

var reference = regexp.MustCompile(`^(?:Bearer |Basic )?\$\{env\.[A-Za-z][A-Za-z0-9_-]{0,63}\}$`)
var normalize = strings.NewReplacer("-", "", "_", "")
var escape = strings.NewReplacer("~", "~0", "/", "~1")
var pointer = regexp.MustCompile(`^(/([^~]|~[01])*)+$`)

func ValidPointer(value string) bool {
	return pointer.MatchString(value)
}

func SensitiveKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	key = normalize.Replace(key)

	switch key {
	case "authorization", "proxyauthorization", "cookie", "setcookie", "password", "passwd", "secret", "clientsecret", "token", "accesstoken", "refreshtoken", "xauthtoken", "xtoken", "apikey", "xapikey", "privatekey":
		return true
	}

	return strings.HasSuffix(key, "apikey")
}

type Policy struct {
	known    func(string) bool
	pointers map[string]bool
}

func NewPolicy(known func(string) bool, pointers []string) Policy {
	p := Policy{known: known, pointers: make(map[string]bool, len(pointers))}

	for _, path := range pointers {
		p.pointers[path] = true
	}

	return p
}

func (p Policy) Redact(value any) any { return p.visit(value, "") }

func (p Policy) visit(value any, path string) any {
	if p.pointers[path] {
		return Mask
	}

	switch v := value.(type) {
	case map[string]any:
		p.object(v, path)
	case []any:
		for i, item := range v {
			v[i] = p.visit(item, path+"/"+strconv.Itoa(i))
		}
	case string:
		if p.known(v) {
			return Mask
		}
	case json.Number:
		if p.known(string(v)) {
			return Mask
		}
	}

	return value
}

func (p Policy) object(v map[string]any, path string) {
	header, _ := v["header"].(string)
	target, _ := v["pointer"].(string)
	kind, _ := v["type"].(string)
	sensitive := kind == "header_equals" && SensitiveKey(header) || kind == "equals" && SensitiveKey(target[strings.LastIndex(target, "/")+1:])

	for key, item := range v {
		if p.known(key) {
			delete(v, key)
			continue
		}

		text, _ := item.(string)

		if (SensitiveKey(key) || sensitive && key == "value") && !reference.MatchString(text) {
			v[key] = Mask
			continue
		}

		if key == "path" {
			if base, _, ok := strings.Cut(text, "?"); ok {
				item = base + "?" + Mask
			}
		}

		v[key] = p.visit(item, path+"/"+escape.Replace(key))
	}
}
