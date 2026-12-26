package web

import (
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

// clientKey identifies the sender of a request for rate limiting. One IPv6
// customer owns a whole /64 network, so that counts as a single client.
func (a *app) clientKey(r *http.Request) string {
	ip := clientIP(r, a.TrustedProxies)
	if ip.Is6() {
		return netip.PrefixFrom(ip.WithZone(""), 64).Masked().String()
	}
	return ip.String()
}

// clientIP returns the address of the client. Behind a proxy the connection
// comes from the proxy, which names the client in X-Forwarded-For. Anybody can
// send that header, so it only counts when it was added by a trusted proxy.
func clientIP(r *http.Request, trusted []netip.Prefix) netip.Addr {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{} // unknown clients share one limit
	}
	ip := peer.Addr().Unmap()

	// Every proxy appends the address it saw, so read from the end and stop
	// at the first address that is not one of our proxies.
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for _, hop := range slices.Backward(hops) {
		if !isTrusted(ip, trusted) {
			break
		}
		previous, err := netip.ParseAddr(strings.TrimSpace(hop))
		if err != nil {
			break
		}
		ip = previous.Unmap()
	}
	return ip
}

func isTrusted(ip netip.Addr, trusted []netip.Prefix) bool {
	return slices.ContainsFunc(trusted, func(p netip.Prefix) bool { return p.Contains(ip) })
}
