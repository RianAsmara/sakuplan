package httpapi

import (
	"net/netip"
	"slices"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// ProxyConfig names the reverse proxies in front of the API. Header is only read
// from requests these peers send; without any, the peer is the client.
type ProxyConfig struct {
	Trusted []netip.Prefix
	Header  string // where they add the address a request came from
}

func (p ProxyConfig) trusts(addr netip.Addr) bool {
	return slices.ContainsFunc(p.Trusted, func(prefix netip.Prefix) bool { return prefix.Contains(addr) })
}

// clientIP walks from the peer back along the forwarded addresses and returns
// the first one that is not a trusted proxy. What lies beyond it was written by
// the client. An unreadable entry ends the walk at the proxy that added it.
//
// fiber's c.IP() is not used: it reads only the first header line, skips what it
// cannot read, and its result may change once the request is over.
func (s *Server) clientIP(c fiber.Ctx) string {
	addr, ok := netip.AddrFromSlice(c.RequestCtx().RemoteIP())
	if !ok {
		return ""
	}
	addr = addr.Unmap()
	if !s.proxies.trusts(addr) {
		return addr.String()
	}
	for _, line := range slices.Backward(c.Request().Header.PeekAll(s.proxies.Header)) {
		for _, entry := range slices.Backward(strings.Split(string(line), ",")) {
			hop, ok := parseHop(strings.TrimSpace(entry))
			if !ok {
				return addr.String()
			}
			if addr = hop; !s.proxies.trusts(addr) {
				return addr.String()
			}
		}
	}
	return addr.String()
}

// parseHop reads an address, with the port some proxies add.
func parseHop(entry string) (netip.Addr, bool) {
	if addr, err := netip.ParseAddr(entry); err == nil {
		return addr.Unmap(), true
	}
	withPort, err := netip.ParseAddrPort(entry)
	return withPort.Addr().Unmap(), err == nil
}
