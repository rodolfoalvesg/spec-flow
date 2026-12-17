package httpexecutor

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

var ErrTarget = errors.New("destino HTTP inválido ou não autorizado")

type Environment struct {
	BaseURL                     string
	Headers                     map[string]string
	AllowLoopback, AllowPrivate bool
}

type resolver interface {
	LookupNetIP(context.Context, string, string) ([]netip.Addr, error)
}

func resolveTarget(ctx context.Context, env Environment, dns resolver) (string, error) {
	u, err := url.Parse(env.BaseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(env.BaseURL, "?#") || strings.HasSuffix(u.Host, ":") {
		return "", ErrTarget
	}

	port := u.Port()
	switch u.Scheme {
	case "http":
		if port == "" {
			port = "80"
		}
	case "https":
		if port == "" {
			port = "443"
		}
	default:
		return "", ErrTarget
	}

	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return "", ErrTarget
	}

	ips, err := dns.LookupNetIP(ctx, "ip", u.Hostname())
	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	if err != nil || len(ips) == 0 {
		return "", ErrTarget
	}

	for _, ip := range ips {
		if !env.allows(ip.Unmap()) {
			return "", ErrTarget
		}
	}

	return net.JoinHostPort(ips[0].Unmap().String(), port), nil
}

func (env Environment) allows(ip netip.Addr) bool {
	if ip.Zone() != "" || ip.String() == "100.100.100.200" || ip.String() == "168.63.129.16" || ip.String() == "fd00:ec2::254" {
		return false
	}

	if ip.IsLoopback() {
		return env.AllowLoopback
	}

	return ip.IsGlobalUnicast() && (!ip.IsPrivate() || env.AllowPrivate)
}

func pinnedDial(address string) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, _ string) (net.Conn, error) {
		var dialer net.Dialer
		return dialer.DialContext(ctx, network, address)
	}
}
