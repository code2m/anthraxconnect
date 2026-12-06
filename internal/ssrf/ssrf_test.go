package ssrf

import (
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/zerodha/logf"
)

func TestGuardBlocksReservedDestinations(t *testing.T) {
	g := &guard{}

	blocked := []string{
		"127.0.0.1:80",
		"127.10.20.30:443",
		"0.0.0.0:80",
		"10.1.2.3:443",
		"172.16.5.4:443",
		"192.168.1.1:80",
		"169.254.169.254:80",
		"100.64.0.1:80",
		"198.18.0.1:80",
		"224.0.0.1:80",
		"255.255.255.255:80",
		"[::1]:80",
		"[::]:80",
		"[fe80::1]:80",
		"[fe80::1%eth0]:80",
		"[fc00::1]:80",
		"[ff02::1]:80",
		"[::ffff:127.0.0.1]:80",
		"[::ffff:10.0.0.1]:80",
		"[2001:db8::1]:80",
		"[64:ff9b::1]:80",
	}

	for _, address := range blocked {
		if err := g.Control("tcp", address, nil); err == nil {
			t.Errorf("Control(%q) allowed a reserved destination", address)
		}
	}
}

func TestGuardAllowsPublicDestinations(t *testing.T) {
	g := &guard{}

	allowed := []string{
		"93.184.216.34:443",
		"8.8.8.8:53",
		"[2606:2800:220:1:248:1893:25c8:1946]:443",
		"[::ffff:8.8.8.8]:443",
	}

	for _, address := range allowed {
		if err := g.Control("tcp", address, nil); err != nil {
			t.Errorf("Control(%q) blocked a public destination: %v", address, err)
		}
	}
}

func TestGuardAllowlistWinsOverBlocklist(t *testing.T) {
	g := &guard{allowed: []netip.Prefix{netip.MustParsePrefix("10.5.0.0/16")}}

	if err := g.Control("tcp", "10.5.1.1:443", nil); err != nil {
		t.Fatalf("allowlisted address was blocked: %v", err)
	}
	if err := g.Control("tcp", "10.6.1.1:443", nil); err == nil {
		t.Fatal("address outside the allowlist was allowed")
	}
}

func TestGuardRejectsNonIPAndMalformedAddresses(t *testing.T) {
	g := &guard{}

	for _, address := range []string{"example.com:443", "not-an-address", "127.0.0.1"} {
		if err := g.Control("tcp", address, nil); err == nil {
			t.Errorf("Control(%q) accepted a non-IP or malformed address", address)
		}
	}
}

func TestGuardErrorNamesTheReason(t *testing.T) {
	g := &guard{}

	err := g.Control("tcp", "169.254.169.254:80", nil)
	if err == nil {
		t.Fatal("expected the metadata address to be blocked")
	}
	if !strings.Contains(err.Error(), "link-local") {
		t.Fatalf("error does not name the blocked range: %v", err)
	}
}

func TestNewControlDisabledReturnsNil(t *testing.T) {
	lo := logf.New(logf.Opts{})
	if c := NewControl(false, []string{"10.0.0.0/8"}, &lo); c != nil {
		t.Fatal("disabled guard should be nil so no dial hook is installed")
	}
}

func TestNewControlSkipsInvalidCIDRs(t *testing.T) {
	lo := logf.New(logf.Opts{})
	c := NewControl(true, []string{"not-a-cidr", "10.5.0.0/16"}, &lo)
	if c == nil {
		t.Fatal("enabled guard should return a control func")
	}
	if err := c("tcp", "10.5.1.1:443", nil); err != nil {
		t.Fatalf("valid allowlist entry was dropped: %v", err)
	}
	if err := c("tcp", "127.0.0.1:443", nil); err == nil {
		t.Fatal("invalid entry should not disable the blocklist")
	}
}

func TestNewTransportAppliesTheGuard(t *testing.T) {
	lo := logf.New(logf.Opts{})
	tr := NewTransport(NewControl(true, nil, &lo), time.Second)

	if tr == http.DefaultTransport {
		t.Fatal("NewTransport must clone the default transport")
	}
	if tr.DialContext == nil {
		t.Fatal("NewTransport left DialContext unset")
	}
	if tr.Proxy == nil {
		t.Fatal("NewTransport dropped the proxy from the default transport")
	}
}
