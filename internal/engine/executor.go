package engine

import (
	"context"
	"time"
)

type Executor interface {
	Execute(context.Context, ResolvedRequest) (Observation, error)
}

type ResolvedRequest struct {
	Method, Path string
	Headers      map[string]string
	Body         []byte
	Timeout      time.Duration
}

type Observation struct {
	Status   int
	Headers  map[string][]string
	Body     []byte
	Duration time.Duration
}
