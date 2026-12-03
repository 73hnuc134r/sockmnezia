package engine

import (
	"context"
	"math/rand/v2"
	"net"
	"net/netip"
	"time"

	"github.com/nuc134r/sockmnezia/core/xrayconf"
)

// ExitIsEntry reports whether ip (the exit address a check saw) is the address the phone connects to: the
// active chain's first hop. Then apps that look up the device's address learn the entry server, which can get
// it blocked (D45). Host names are resolved (the phone resolves them anyway to connect).
func (e *Engine) ExitIsEntry(ctx context.Context, ip string) bool {
	exit, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	e.mu.Lock()
	var entry string
	if c := e.activeChainLocked(); c != nil {
		if hops, err := e.hopsLocked(c, e.amneziaConfigLocked()); err == nil {
			if addrs, _ := xrayconf.Hops(hops); len(addrs) > 0 {
				entry = addrs[0]
			}
		}
	}
	e.mu.Unlock()
	return sameHost(ctx, entry, exit)
}

func sameHost(ctx context.Context, host string, ip netip.Addr) bool {
	if host == "" {
		return false
	}
	if a, err := netip.ParseAddr(host); err == nil {
		return a.Unmap() == ip.Unmap()
	}
	cx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupNetIP(cx, "ip", host)
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if a.Unmap() == ip.Unmap() {
			return true
		}
	}
	return false
}

// Tests of saved chains and servers take turns per entry host, with a short random pause first: several TLS
// handshakes to one server name in a burst can make DPI freeze the node for minutes (D45).
func (e *Engine) hostTurn(ctx context.Context, c *Chain) (release func(), err error) {
	host := ""
	e.mu.Lock()
	if c != nil {
		if hops, err := e.hopsLocked(c, e.amneziaConfigLocked()); err == nil {
			if addrs, _ := xrayconf.Hops(hops); len(addrs) > 0 {
				host = addrs[0]
			}
		}
	}
	e.mu.Unlock()
	if host == "" {
		return func() {}, nil
	}
	v, _ := e.hostTurns.LoadOrStore(host, make(chan struct{}, 1))
	turn := v.(chan struct{})
	select {
	case turn <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case <-time.After(time.Duration(150+rand.IntN(450)) * time.Millisecond):
	case <-ctx.Done():
		<-turn
		return nil, ctx.Err()
	}
	return func() { <-turn }, nil
}
