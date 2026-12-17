package httpexecutor

import (
	"compress/gzip"
	"errors"
	"io"
	"net/http"
	"strings"
)

const MaxResponseBytes = 1 << 20

var (
	ErrResponseTooLarge = errors.New("resposta excede 1 MiB")
	ErrResponse         = errors.New("falha na leitura da resposta HTTP")
)

func readBody(method string, resp *http.Response) ([]byte, error) {
	if method == "HEAD" || resp.StatusCode == 204 || resp.StatusCode == 304 {
		return nil, nil
	}

	var reader io.Reader = resp.Body

	switch strings.ToLower(strings.Join(resp.Header.Values("Content-Encoding"), ",")) {
	case "", "identity":
	case "gzip":
		gz, err := gzip.NewReader(reader)
		if err != nil {
			return nil, ErrResponse
		}

		defer gz.Close()

		reader = gz
	default:
		return nil, ErrResponse
	}

	body, err := io.ReadAll(io.LimitReader(reader, MaxResponseBytes+1))
	if err != nil {
		return nil, ErrResponse
	}

	if len(body) > MaxResponseBytes {
		return nil, ErrResponseTooLarge
	}

	return body, nil
}
