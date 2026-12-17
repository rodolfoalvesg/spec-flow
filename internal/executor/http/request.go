package httpexecutor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"flowspec/internal/engine"
)

var ErrRequest = errors.New("requisição HTTP inválida")

func (e *Executor) request(ctx context.Context, in engine.ResolvedRequest) (*http.Request, error) {
	switch in.Method {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
	default:
		return nil, ErrRequest
	}

	if !strings.HasPrefix(in.Path, "/") || strings.HasPrefix(in.Path, "//") || strings.ContainsAny(in.Path, "#\\") {
		return nil, ErrRequest
	}

	req, err := http.NewRequestWithContext(ctx, in.Method, e.base+in.Path, bytes.NewReader(in.Body))
	if err != nil {
		return nil, ErrRequest
	}

	if in.Body != nil {
		if !json.Valid(in.Body) {
			return nil, ErrRequest
		}

		req.Header.Set("Content-Type", "application/json")
	}

	req.Header.Set("Accept-Encoding", "gzip")

	for _, headers := range []map[string]string{e.headers, in.Headers} {
		for name, value := range headers {
			if strings.EqualFold(name, "Host") {
				return nil, ErrRequest
			}

			req.Header.Set(name, value)
		}
	}

	return req, nil
}
