package assertion

import (
	"encoding/json"
	"strings"

	"flowspec/internal/engine"
	"flowspec/internal/manifest"
	"flowspec/internal/variable"

	"github.com/google/cel-go/common/types"
)

func activation(s manifest.Scenario, obs engine.Observation, vars *variable.Context, body func() (any, error)) map[string]any {
	r := s.Request
	reqHeaders := map[string]any{}
	resHeaders := map[string]any{}

	for key, value := range r.Headers {
		if publicHeader(key, vars) {
			reqHeaders[key] = value
		}
	}

	for key, values := range obs.Headers {
		if publicHeader(key, vars) {
			resHeaders[key] = strings.Join(values, ", ")
		}
	}

	request := map[string]any{"method": r.Method, "path": r.Path, "headers": reqHeaders, "body": nil}

	if r.Body != nil {
		value, err := variable.DecodeJSON(r.Body)
		if err != nil {
			value = types.NewErr("JSON inválido")
		}

		request["body"] = value
	}

	value, err := body()
	if err != nil {
		value = types.NewErr("JSON inválido")
	}

	response := map[string]any{
		"status":      int64(obs.Status),
		"headers":     resHeaders,
		"duration_ms": obs.Duration.Milliseconds(),
		"body":        value,
	}

	return map[string]any{
		"request":  convert(request, vars),
		"response": convert(response, vars),
		"vars":     convert(vars.PublicValues(), vars),
	}
}

func publicHeader(key string, vars *variable.Context) bool {
	switch strings.ToLower(key) {
	case "authorization", "proxy-authorization", "cookie", "set-cookie", "x-api-key", "api-key":
		return false
	}

	return !vars.ContainsSecret(key)
}

func convert(value any, vars *variable.Context) any {
	switch v := value.(type) {
	case json.Number:
		if strings.ContainsAny(string(v), ".eE") {
			if n, err := v.Float64(); err == nil {
				return n
			}
		} else if n, err := v.Int64(); err == nil {
			return n
		}

		return types.NewErr("número fora do intervalo")
	case string:
		if vars.ContainsSecret(v) {
			return types.NewErr("valor protegido")
		}
	case map[string]any:
		result := make(map[string]any, len(v))

		for key, item := range v {
			if !vars.ContainsSecret(key) {
				result[key] = convert(item, vars)
			}
		}

		return result
	case []any:
		result := make([]any, len(v))

		for i, item := range v {
			result[i] = convert(item, vars)
		}

		return result
	}

	return value
}
