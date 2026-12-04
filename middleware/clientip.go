package middleware

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/Toolifya/bracket/http"
)

// DefaultClientIPHeader is the forwarding header read by ClientIP.
const DefaultClientIPHeader = "X-Forwarded-For"

const clientIPKey = "bracket.client_ip"

// ClientIPConfig configures ClientIP.
type ClientIPConfig struct {
	// TrustedProxies lists trusted proxy IP addresses or CIDR prefixes.
	// Empty means forwarding headers are ignored.
	TrustedProxies []string
	// Header is the forwarding header. It defaults to X-Forwarded-For.
	Header string
}

// ClientIP resolves the real client address for each request. Forwarding
// headers are trusted only when the immediate peer matches a configured
// trusted proxy. The result is available through ClientIPFrom (and ClientIPKey
// uses it automatically for rate limiting).
func ClientIP(config ClientIPConfig) (http.Middleware, error) {
	header := strings.TrimSpace(config.Header)
	if header == "" {
		header = DefaultClientIPHeader
	}
	if !validHeaderName(header) {
		return nil, fmt.Errorf("middleware: invalid client IP header %q", header)
	}
	trusted := make([]netip.Prefix, 0, len(config.TrustedProxies))
	for _, raw := range config.TrustedProxies {
		prefix, err := parseTrustedProxy(raw)
		if err != nil {
			return nil, err
		}
		trusted = append(trusted, prefix)
	}

	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Request == nil {
				return http.Internal("middleware: request context is missing")
			}
			if ip, ok := resolveClientIP(c.Request.RemoteAddr, c.Request.Header.Values(header), trusted); ok {
				c.Set(clientIPKey, ip.String())
			}
			return next(c)
		}
	}, nil
}

// ClientIPFrom returns the address resolved by ClientIP. Without the
// middleware it falls back to the host in RemoteAddr and never trusts
// forwarding headers.
func ClientIPFrom(c *http.Context) string {
	if c == nil {
		return ""
	}
	if value, ok := c.Get(clientIPKey).(string); ok {
		return value
	}
	if c.Request == nil {
		return ""
	}
	if ip, ok := parseRemoteAddr(c.Request.RemoteAddr); ok {
		return ip.String()
	}
	return c.Request.RemoteAddr
}

func resolveClientIP(remote string, values []string, trusted []netip.Prefix) (netip.Addr, bool) {
	remoteIP, ok := parseRemoteAddr(remote)
	if !ok {
		return netip.Addr{}, false
	}
	if !isTrustedProxy(remoteIP, trusted) {
		return remoteIP, true
	}

	chain := make([]netip.Addr, 0, len(values))
	for _, value := range values {
		for _, token := range strings.Split(value, ",") {
			if ip, ok := parseForwardedIP(token); ok {
				chain = append(chain, ip)
			}
		}
	}
	if len(chain) == 0 {
		return remoteIP, true
	}
	for index := len(chain) - 1; index >= 0; index-- {
		if !isTrustedProxy(chain[index], trusted) {
			return chain[index], true
		}
	}
	return chain[0], true
}

func parseRemoteAddr(value string) (netip.Addr, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return netip.Addr{}, false
	}
	if addrPort, err := netip.ParseAddrPort(value); err == nil {
		return addrPort.Addr().Unmap(), true
	}
	if addr, err := netip.ParseAddr(value); err == nil {
		return addr.Unmap(), true
	}
	return netip.Addr{}, false
}

func parseForwardedIP(value string) (netip.Addr, bool) {
	value = strings.Trim(strings.TrimSpace(value), `"`)
	if value == "" {
		return netip.Addr{}, false
	}
	if addr, err := netip.ParseAddr(value); err == nil {
		return addr.Unmap(), true
	}
	if addrPort, err := netip.ParseAddrPort(value); err == nil {
		return addrPort.Addr().Unmap(), true
	}
	return netip.Addr{}, false
}

func parseTrustedProxy(value string) (netip.Prefix, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return netip.Prefix{}, fmt.Errorf("middleware: trusted proxy must not be empty")
	}
	if prefix, err := netip.ParsePrefix(value); err == nil {
		return prefix.Masked(), nil
	}
	if addr, err := netip.ParseAddr(value); err == nil {
		addr = addr.Unmap()
		bits := 128
		if addr.Is4() {
			bits = 32
		}
		return netip.PrefixFrom(addr, bits), nil
	}
	return netip.Prefix{}, fmt.Errorf("middleware: invalid trusted proxy %q", value)
}

func isTrustedProxy(ip netip.Addr, trusted []netip.Prefix) bool {
	for _, prefix := range trusted {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}
