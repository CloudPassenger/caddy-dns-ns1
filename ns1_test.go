package ns1

import (
	"testing"

	ns1 "github.com/CloudPassenger/libdns-ns1"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
)

func TestTooManyArgs(t *testing.T) {
	config := "ns1 token extra"
	d := caddyfile.NewTestDispenser(config)
	p := Provider{&ns1.Provider{}}

	if err := p.UnmarshalCaddyfile(d); err == nil {
		t.Fatal("expected error for extra arg")
	}
}
