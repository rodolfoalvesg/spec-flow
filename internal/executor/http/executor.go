package httpexecutor

import (
	"context"
	"errors"
	"maps"
	"net"
	"net/http"
	"strings"
	"time"

	"flowspec/internal/engine"
)

const DefaultTimeout = 5 * time.Second

var ErrTransport = errors.New("falha no transporte HTTP")

type Executor struct {
	base      string
	headers   map[string]string
	transport *http.Transport
}

var _ engine.Executor = (*Executor)(nil)

func New(ctx context.Context, env Environment) (*Executor, error) {
	ctx, cancel := context.WithTimeout(ctx, DefaultTimeout)
	defer cancel()

	address, err := resolveTarget(ctx, env, net.DefaultResolver)
	if err != nil {
		return nil, err
	}

	// A fresh connection per request prevents retries on stale pooled connections.
	return &Executor{
		base:    strings.TrimRight(env.BaseURL, "/"),
		headers: maps.Clone(env.Headers),
		transport: &http.Transport{
			DialContext:            pinnedDial(address),
			DisableKeepAlives:      true,
			DisableCompression:     true,
			MaxResponseHeaderBytes: maxHeaders,
		},
	}, nil
}

func (e *Executor) Execute(ctx context.Context, input engine.ResolvedRequest) (engine.Observation, error) {
	var obs engine.Observation

	if input.Timeout == 0 {
		input.Timeout = DefaultTimeout
	}

	if input.Timeout < 0 || input.Timeout > time.Minute {
		return obs, ErrRequest
	}

	ctx, cancel := context.WithTimeout(ctx, input.Timeout)
	defer cancel()

	req, err := e.request(ctx, input)
	if err != nil {
		return obs, err
	}

	start := time.Now()
	// A single round trip leaves redirects and cookies to the caller.
	resp, err := e.transport.RoundTrip(req)
	if err != nil {
		if ctx.Err() != nil {
			return obs, ctx.Err()
		}

		return obs, ErrTransport
	}

	defer resp.Body.Close()

	body, err := readBody(input.Method, resp)
	if ctx.Err() != nil {
		return obs, ctx.Err()
	}

	if err != nil {
		return obs, err
	}

	return engine.Observation{
		Status:   resp.StatusCode,
		Headers:  resp.Header,
		Body:     body,
		Duration: time.Since(start),
	}, nil
}
