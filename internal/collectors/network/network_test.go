package network

import "testing"

func TestResolveDNSReturnsEmptyForListenAddress(t *testing.T) {
	got := resolveDNS("0.0.0.0:80")
	if got != "" {
		t.Fatalf("expected empty DNS for listen address, got %q", got)
	}
}

func TestResolveDNSCanResolveLocalhost(t *testing.T) {
	got := resolveDNS("127.0.0.1:80")
	if got == "" {
		t.Skip("reverse DNS for 127.0.0.1 is unavailable on this system")
	}
}

func TestResolveDNSReturnsEmptyForMalformedAddress(t *testing.T) {
	got := resolveDNS("not-an-address")
	if got != "" {
		t.Fatalf("expected empty DNS for malformed address, got %q", got)
	}
}