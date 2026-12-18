package httpexecutor

import (
	"errors"
	"net/netip"
	"strings"
	"testing"

	"flowspec/internal/engine"
)

func TestAddressPolicy(t *testing.T) {
	for _, test := range []struct {
		ip                   string
		local, private, want bool
	}{
		{"127.0.0.1", false, true, false},
		{"::1", true, false, true},
		{"::ffff:127.0.0.1", false, false, false},
		{"10.5.4.3", true, false, false},
		{"10.5.4.3", false, true, true},
		{"fd01::5", false, true, true},
		{"169.254.169.254", true, true, false},
		{"fd00:ec2::254", true, true, false},
		{"168.63.129.16", true, true, false},
		{"100.100.100.200", true, true, false},
		{"0.0.0.0", true, true, false},
		{"fe80::1", true, true, false},
		{"64:ff9b::1", true, true, false},
		{"1.1.1.1", false, false, true},
	} {
		env := Environment{AllowLoopback: test.local, AllowPrivate: test.private}
		if env.allows(netip.MustParseAddr(test.ip)) != test.want {
			t.Error(test.ip)
		}
	}
}

func TestUnsafeHeaders(t *testing.T) {
	executor := Executor{base: "https://example.org"}

	for _, headers := range []map[string]string{
		{"Host": "test"}, {"X-HTTP-Method-Override": "DELETE"}, {"X-Test": "a\nb"}, {"Content-Length": "10"},
		{"X-Test": "a", "X-test": "b"}, {"X-Large": strings.Repeat("a", maxHeaders)},
	} {
		_, err := executor.request(t.Context(), engine.ResolvedRequest{Method: "GET", Path: "/", Headers: headers})
		if !errors.Is(err, ErrRequest) {
			t.Fatal("header inválido aceito")
		}
	}
}
