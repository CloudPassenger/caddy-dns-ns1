package ns1

import (
	"os"
	"testing"
	"time"

	ns1 "github.com/CloudPassenger/libdns-ns1"
	"github.com/caddyserver/caddy/v2"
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

func TestSingleArg(t *testing.T) {
	config := "ns1 abc123"
	d := caddyfile.NewTestDispenser(config)
	p := Provider{&ns1.Provider{}}

	if err := p.UnmarshalCaddyfile(d); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Provider.APIKey != "abc123" {
		t.Fatalf("expected APIKey %q, got %q", "abc123", p.Provider.APIKey)
	}
}

func TestAPIKeyInBlock(t *testing.T) {
	config := "ns1 {\n  api_key abc123\n}"
	d := caddyfile.NewTestDispenser(config)
	p := Provider{&ns1.Provider{}}

	if err := p.UnmarshalCaddyfile(d); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Provider.APIKey != "abc123" {
		t.Fatalf("expected APIKey %q, got %q", "abc123", p.Provider.APIKey)
	}
}

func TestEmptyConfig(t *testing.T) {
	config := "ns1"
	d := caddyfile.NewTestDispenser(config)
	p := Provider{&ns1.Provider{}}

	if err := p.UnmarshalCaddyfile(d); err == nil {
		t.Fatal("expected error for missing API key")
	}
}

func TestUnknownSubdirective(t *testing.T) {
	config := "ns1 abc123 {\n  unknown_key value\n}"
	d := caddyfile.NewTestDispenser(config)
	p := Provider{&ns1.Provider{}}

	if err := p.UnmarshalCaddyfile(d); err == nil {
		t.Fatal("expected error for unknown subdirective")
	}
}

func TestTimeoutValid(t *testing.T) {
	config := "ns1 abc123 {\n  timeout 5s\n}"
	d := caddyfile.NewTestDispenser(config)
	p := Provider{&ns1.Provider{}}

	if err := p.UnmarshalCaddyfile(d); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Provider.Timeout != 5*time.Second {
		t.Fatalf("expected timeout %s, got %s", 5*time.Second, p.Provider.Timeout)
	}
}

func TestTimeoutInvalid(t *testing.T) {
	config := "ns1 abc123 {\n  timeout invalid\n}"
	d := caddyfile.NewTestDispenser(config)
	p := Provider{&ns1.Provider{}}

	if err := p.UnmarshalCaddyfile(d); err == nil {
		t.Fatal("expected error for invalid timeout")
	}
}

func TestAPIKeyMissingArg(t *testing.T) {
	config := "ns1 abc123 {\n  api_key\n}"
	d := caddyfile.NewTestDispenser(config)
	p := Provider{&ns1.Provider{}}

	if err := p.UnmarshalCaddyfile(d); err == nil {
		t.Fatal("expected error for api_key without value")
	}
}

func TestTimeoutMissingArg(t *testing.T) {
	config := "ns1 abc123 {\n  timeout\n}"
	d := caddyfile.NewTestDispenser(config)
	p := Provider{&ns1.Provider{}}

	if err := p.UnmarshalCaddyfile(d); err == nil {
		t.Fatal("expected error for timeout without value")
	}
}

func TestTimeoutTooManyArgs(t *testing.T) {
	config := "ns1 abc123 {\n  timeout 5s extra\n}"
	d := caddyfile.NewTestDispenser(config)
	p := Provider{&ns1.Provider{}}

	if err := p.UnmarshalCaddyfile(d); err == nil {
		t.Fatal("expected error for timeout with extra argument")
	}
}

func TestProvisionReplacesEnvVar(t *testing.T) {
	os.Setenv("NS1_API_KEY", "expected-value")
	defer os.Unsetenv("NS1_API_KEY")

	p := Provider{&ns1.Provider{APIKey: "{env.NS1_API_KEY}"}}
	if err := p.Provision(caddy.Context{}); err != nil {
		t.Fatal(err)
	}
	if p.Provider.APIKey != "expected-value" {
		t.Fatalf("expected APIKey %q, got %q", "expected-value", p.Provider.APIKey)
	}
}
