package web

import (
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestClientKey(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("172.18.0.0/16")}
	tests := []struct {
		name         string
		remoteAddr   string
		forwardedFor []string
		want         string
	}{
		{"direct connection", "203.0.113.7:1234", nil, "203.0.113.7"},
		{"header from an untrusted client", "203.0.113.7:1234", []string{"198.51.100.1"}, "203.0.113.7"},
		{"through the proxy", "172.18.0.5:1234", []string{"203.0.113.7"}, "203.0.113.7"},
		{"client forged an earlier entry", "172.18.0.5:1234", []string{"198.51.100.1, 203.0.113.7"}, "203.0.113.7"},
		{"forged entry in its own header", "172.18.0.5:1234", []string{"198.51.100.1", "203.0.113.7"}, "203.0.113.7"},
		{"two proxies", "172.18.0.5:1234", []string{"203.0.113.7, 172.18.0.9"}, "203.0.113.7"},
		{"proxy without header", "172.18.0.5:1234", nil, "172.18.0.5"},
		{"proxy with garbage", "172.18.0.5:1234", []string{"hello"}, "172.18.0.5"},
		{"IPv4 written as IPv6", "[::ffff:203.0.113.7]:1234", nil, "203.0.113.7"},
		{"IPv6 counts per network", "[2001:db8:1:2:3:4:5:6]:1234", nil, "2001:db8:1:2::/64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tt.remoteAddr
			for _, v := range tt.forwardedFor {
				r.Header.Add("X-Forwarded-For", v)
			}
			a := &app{Options: Options{TrustedProxies: trusted}}
			if got := a.clientKey(r); got != tt.want {
				t.Errorf("clientKey() = %q, want %q", got, tt.want)
			}
		})
	}
}
