package ratelimit

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// clientKey returns the key to limit r by: the address of the client that
// sent it. Behind a reverse proxy every request comes from the proxy, so
// when the direct peer is one of trusted, the client is read from the
// X-Forwarded-For header instead.
//
// Each proxy appends the address it received the request from, so the
// header is read from the right. The first address that is not a trusted
// proxy is the client. Addresses to the left of it were written by the
// client itself and could be anything.
func clientKey(r *http.Request, trusted []netip.Prefix) string {
	peer, ok := parseAddr(r.RemoteAddr)
	if !ok {
		return r.RemoteAddr
	}
	if !isTrusted(peer, trusted) {
		return peer.String()
	}
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		hop, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			// A malformed entry ends what we can trust. The last good
			// address is the closest we can get to the client.
			break
		}
		peer = hop.Unmap()
		if !isTrusted(peer, trusted) {
			break
		}
	}
	return peer.String()
}

// parseAddr reads the address part of a "host:port" RemoteAddr. It also
// accepts a bare address, which some test servers and proxies send.
func parseAddr(remote string) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}

// isTrusted reports whether addr is inside one of the trusted prefixes.
func isTrusted(addr netip.Addr, trusted []netip.Prefix) bool {
	for _, p := range trusted {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}
