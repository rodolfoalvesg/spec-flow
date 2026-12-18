package httpexecutor

import (
	"net/http"
	"strings"

	"golang.org/x/net/http/httpguts"
)

const maxHeaders = 64 << 10

func applyHeaders(dst http.Header, layers ...map[string]string) error {
	size := 0

	for _, headers := range layers {
		seen := make(map[string]bool, len(headers))

		for name, value := range headers {
			canonical := http.CanonicalHeaderKey(name)
			size += len(name) + len(value) + 4

			if size > maxHeaders || seen[canonical] || !httpguts.ValidHeaderFieldName(name) || !httpguts.ValidHeaderFieldValue(value) {
				return ErrRequest
			}

			switch strings.ToLower(name) {
			case "host", "connection", "transfer-encoding", "content-length", "upgrade", "proxy-authorization", "proxy-connection", "trailer", "te", "x-http-method-override", "x-http-method", "x-method-override":
				return ErrRequest
			}

			seen[canonical] = true
			dst.Set(canonical, value)
		}
	}

	return nil
}
