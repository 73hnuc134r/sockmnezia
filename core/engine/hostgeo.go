package engine

import (
	"context"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/nuc134r/sockmnezia/core/geo"
)

// Host countries (D51): a server's host is shown with the geoip country of its address. A name is resolved
// with the system resolver (the same lookup Xray makes when it dials a first hop) and cached: found answers for
// a day, failures for an hour. A list asks for unknown hosts and waits at most hostLookupWait; Status only reads
// the cache, so it never waits on DNS.

const (
	hostLookupWait = 3 * time.Second
	hostGeoTTL     = 24 * time.Hour
	hostGeoFailTTL = 10 * time.Minute
)

type hostGeoEntry struct {
	country string
	at      time.Time
	ok      bool
}

type hostGeoCache struct {
	mu      sync.Mutex
	m       map[string]hostGeoEntry
	busy    map[string]bool // lookups in flight
	notify  func()          // SetOnHostCountries
	pending bool            // a notify call is scheduled
}

// SetOnHostCountries sets f, called (once for a burst) when a lookup that finished after the list was returned found
// a new country: the app then reloads its lists. A list asked for before the network works, or while the lookups
// take longer than the list waits, would otherwise miss those countries until something else reloads it.
func (e *Engine) SetOnHostCountries(f func()) {
	e.hostGeo.mu.Lock()
	e.hostGeo.notify = f
	e.hostGeo.mu.Unlock()
}

// RetryHostCountries forgets failed lookups, so the next list tries them again (called when the proxy starts: a
// TUN kill switch or a network that just came up can make lookups fail before that).
func (e *Engine) RetryHostCountries() {
	c := &e.hostGeo
	c.mu.Lock()
	for h, en := range c.m {
		if !en.ok {
			delete(c.m, h)
		}
	}
	c.mu.Unlock()
}

// resolveReserved lets tests resolve reserved names through a replaced lookupHostIPs.
var resolveReserved = false

// lookupHostIPs resolves a name (replaced in tests).
var lookupHostIPs = func(ctx context.Context, host string) ([]net.IP, error) {
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		ips = append(ips, a.IP)
	}
	return ips, err
}

// reservedName reports names that never resolve to real servers (RFC 2606/6761: example domains, .test,
// .invalid, .localhost): they are not looked up, so tests and CI make no DNS queries.
func reservedName(h string) bool {
	h = strings.ToLower(strings.TrimSuffix(h, "."))
	for _, s := range []string{"example.com", "example.net", "example.org", "test", "invalid", "localhost", "example"} {
		if h == s || strings.HasSuffix(h, "."+s) {
			return true
		}
	}
	return false
}

// cachedHostCountry is the country of host: from the geoip file for an IP literal, from the cache for a name
// ("" when unknown yet).
func (e *Engine) cachedHostCountry(host string) string {
	if net.ParseIP(host) != nil {
		return geo.LookupCountry(e.GeoDir(), host)
	}
	e.hostGeo.mu.Lock()
	defer e.hostGeo.mu.Unlock()
	return e.hostGeo.m[host].country
}

// hostCountries returns the countries of hosts, resolving names that are not cached (or expired) in parallel
// and waiting at most hostLookupWait; lookups still running after that finish in the background and fill
// the cache for the next call.
func (e *Engine) hostCountries(hosts []string) map[string]string {
	out := map[string]string{}
	var wg sync.WaitGroup
	now := time.Now()
	c := &e.hostGeo
	c.mu.Lock()
	if c.m == nil {
		c.m, c.busy = map[string]hostGeoEntry{}, map[string]bool{}
	}
	for _, h := range hosts {
		if h == "" || out[h] != "" {
			continue
		}
		if net.ParseIP(h) != nil {
			out[h] = geo.LookupCountry(e.GeoDir(), h)
			continue
		}
		en, ok := c.m[h]
		ttl := hostGeoFailTTL
		if en.ok {
			ttl = hostGeoTTL
		}
		out[h] = en.country
		if (ok && now.Sub(en.at) < ttl) || c.busy[h] {
			continue
		}
		if reservedName(h) && !resolveReserved {
			continue
		}
		c.busy[h] = true
		wg.Add(1)
		go func(h string) {
			defer wg.Done()
			e.resolveHostCountry(h)
		}(h)
	}
	c.mu.Unlock()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(hostLookupWait):
	}
	c.mu.Lock()
	for h := range out {
		if en, ok := c.m[h]; ok && net.ParseIP(h) == nil {
			out[h] = en.country
		}
	}
	c.mu.Unlock()
	return out
}

func (e *Engine) resolveHostCountry(host string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ips, err := lookupHostIPs(ctx, host)
	country := ""
	// IPv4 first: the geoip file and the servers' own answers are mostly IPv4.
	for _, v4 := range []bool{true, false} {
		for _, ip := range ips {
			if (ip.To4() != nil) == v4 && country == "" {
				country = geo.LookupCountry(e.GeoDir(), ip.String())
			}
		}
	}
	c := &e.hostGeo
	c.mu.Lock()
	changed := country != "" && c.m[host].country != country
	c.m[host] = hostGeoEntry{country: country, at: time.Now(), ok: err == nil && country != ""}
	delete(c.busy, host)
	if changed && c.notify != nil && !c.pending {
		c.pending = true
		f := c.notify
		time.AfterFunc(500*time.Millisecond, func() {
			c.mu.Lock()
			c.pending = false
			c.mu.Unlock()
			f()
		})
	}
	c.mu.Unlock()
}
