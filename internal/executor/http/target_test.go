package httpexecutor

import (
	"context"
	"errors"
	"net/netip"
	"testing"

	"flowspec/internal/engine"
)

type staticDNS []netip.Addr

func (ips staticDNS) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	return ips, nil
}

func TestBlockedTarget(t *testing.T) {
	env := Environment{BaseURL: "https://example.org"}

	for _, ip := range []string{"127.0.0.1", "10.0.0.1", "::ffff:169.254.169.254", "fd00:ec2::254"} {
		dns := staticDNS{netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr(ip)}

		if _, err := resolveTarget(t.Context(), env, dns); !errors.Is(err, ErrTarget) {
			t.Errorf("destino aceito: %s", ip)
		}
	}
}

func TestInvalidPath(t *testing.T) {
	e := Executor{base: "https://example.org"}

	for _, path := range []string{"https://other.example", "//other.example", "/users#fragment", ""} {
		_, err := e.request(t.Context(), engine.ResolvedRequest{Method: "GET", Path: path})
		if !errors.Is(err, ErrRequest) {
			t.Errorf("caminho aceito: %s", path)
		}
	}
}
