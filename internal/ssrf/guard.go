package ssrf

import (
	"fmt"
	"net"
	"net/netip"
	"syscall"
)

// blockedRange is a destination range an outbound request must never reach,
// together with the reason it is blocked so the error is actionable.
type blockedRange struct {
	prefix netip.Prefix
	reason string
}

// blockedRanges covers loopback, private, link-local, carrier-grade NAT,
// documentation, benchmarking and multicast/reserved space for both address
// families. Checks run after name resolution and before the TCP handshake, so
// a hostname that resolves to an internal address is rejected too, which also
// closes the DNS-rebinding window.
var blockedRanges = []blockedRange{
	// IPv4.
	{netip.MustParsePrefix("0.0.0.0/8"), "unspecified network"},
	{netip.MustParsePrefix("10.0.0.0/8"), "private network"},
	{netip.MustParsePrefix("100.64.0.0/10"), "carrier-grade NAT"},
	{netip.MustParsePrefix("127.0.0.0/8"), "loopback"},
	{netip.MustParsePrefix("169.254.0.0/16"), "link-local"},
	{netip.MustParsePrefix("172.16.0.0/12"), "private network"},
	{netip.MustParsePrefix("192.0.0.0/24"), "IETF protocol assignments"},
	{netip.MustParsePrefix("192.0.2.0/24"), "documentation range"},
	{netip.MustParsePrefix("192.88.99.0/24"), "6to4 relay anycast"},
	{netip.MustParsePrefix("192.168.0.0/16"), "private network"},
	{netip.MustParsePrefix("198.18.0.0/15"), "benchmarking range"},
	{netip.MustParsePrefix("198.51.100.0/24"), "documentation range"},
	{netip.MustParsePrefix("203.0.113.0/24"), "documentation range"},
	{netip.MustParsePrefix("224.0.0.0/4"), "multicast"},
	{netip.MustParsePrefix("240.0.0.0/4"), "reserved"},

	// IPv6.
	{netip.MustParsePrefix("::/128"), "unspecified address"},
	{netip.MustParsePrefix("::1/128"), "loopback"},
	{netip.MustParsePrefix("64:ff9b::/96"), "NAT64"},
	{netip.MustParsePrefix("64:ff9b:1::/48"), "NAT64 local use"},
	{netip.MustParsePrefix("100::/64"), "discard-only range"},
	{netip.MustParsePrefix("2001::/23"), "IETF protocol assignments"},
	{netip.MustParsePrefix("2001:db8::/32"), "documentation range"},
	{netip.MustParsePrefix("2002::/16"), "6to4"},
	{netip.MustParsePrefix("3fff::/20"), "documentation range"},
	{netip.MustParsePrefix("5f00::/16"), "segment routing SIDs"},
	{netip.MustParsePrefix("fc00::/7"), "unique local address"},
	{netip.MustParsePrefix("fe80::/10"), "link-local"},
	{netip.MustParsePrefix("ff00::/8"), "multicast"},
}

// guard blocks dials to reserved destinations. Anything matching an allowlist
// prefix is reachable even when it falls inside a blocked range.
type guard struct {
	allowed []netip.Prefix
}

// Control is a net.Dialer.Control callback. It receives the already-resolved
// destination, so the IP handed to connect(2) is the one that gets checked.
func (g *guard) Control(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("ssrf: malformed dial address %q: %w", address, err)
	}

	addr, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("ssrf: dial address %q is not an IP: %w", host, err)
	}

	// Drop any IPv6 zone and collapse IPv4-in-IPv6 so one check covers both.
	addr = addr.WithZone("").Unmap()

	for _, prefix := range g.allowed {
		if prefix.Contains(addr) {
			return nil
		}
	}

	for _, r := range blockedRanges {
		if r.prefix.Contains(addr) {
			return fmt.Errorf("ssrf: dial to %s blocked (%s)", addr, r.reason)
		}
	}

	return nil
}
