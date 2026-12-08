// Package xrayconf builds the Xray config the app runs (plan §4.4, §5.1, §5.3). Every security rule lives
// here, not in the UI: whatever the caller passes, the result has authenticated inbounds on the chosen
// address only, no API/stats/extra inbounds, the locked private-address block first, and a fail-closed
// outbound chain.
package xrayconf

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/nuc134r/sockmnezia/core/links"
	"github.com/nuc134r/sockmnezia/core/routing"
)

// Mode is the legacy outbound selection (state version 1); the engine migrates it to chains.
type Mode string

const (
	ModeAmnezia    Mode = "amnezia"     // Amnezia only
	ModeAmneziaOwn Mode = "amnezia_own" // Amnezia -> own server
	ModeOwn        Mode = "own"         // own server only
)

// Hop is one element of an outbound chain: exactly one of Amnezia (the gateway's Xray client config, which
// may itself be a relay chain), Own (a saved own server) or Group (several own servers, D46) is set. Hops are
// listed from the phone outwards: the first one is dialed directly, every later one through the hop before it,
// the last one is the exit.
type Hop struct {
	Amnezia json.RawMessage
	Own     links.Outbound
	// Group: Xray probes the members and uses a live one (Strategy); see Outbounds for how paths are built.
	Group    []links.Outbound
	Strategy string // StrategyFastest (default) or StrategyAnyLive
}

// AmneziaHop, OwnHop and GroupHop build a Hop.
func AmneziaHop(cfg json.RawMessage) Hop { return Hop{Amnezia: cfg} }
func OwnHop(o links.Outbound) Hop        { return Hop{Own: o} }
func GroupHop(members []links.Outbound, strategy string) Hop {
	return Hop{Group: members, Strategy: strategy}
}

// Group strategies (Xray balancer strategy types).
const (
	StrategyFastest = "leastPing" // the live member with the lowest probe delay
	StrategyAnyLive = "random"    // any live member
	// StrategyPriority: the first live member in the group's order. Xray has no such strategy: the balancer
	// uses roundRobin (live members in turn), and runner pins it to the first live path in tag order (exit-01
	// first) through Xray's balancer override; with no live path the override is cleared and the balancer falls
	// back to block (D51).
	StrategyPriority = "roundRobin"
)

// Group limits: members per group, and outbounds per config (a group before another hop repeats that hop once
// per member, so groups in a row multiply).
const (
	MaxGroup     = 8
	MaxOutbounds = 24
)

// Probe is how Xray checks group members (burstObservatory): ProbeSamples requests to URL through each path
// every Interval, at random moments of it (D45: no bursts), the first round right at start. A path is live while
// any of its last ProbeSamples requests (within two intervals) succeeded, so one slow or lost request does not
// take it out (D50).
type Probe struct {
	URL      string
	Interval time.Duration
}

// DefaultProbeInterval is used when Probe.Interval is zero.
const DefaultProbeInterval = 3 * time.Minute

// ProbeSamples is the number of probe requests per path per interval; ProbeTimeout bounds each (a fresh
// connection through a chain can take several seconds: several handshakes on a slow line).
const (
	ProbeSamples = 3
	ProbeTimeout = 10 * time.Second
)

// MaxHops limits the chain length: every hop adds latency and a point of failure.
const MaxHops = 5

// Chain errors (wrapped in *Error with Field "chain" or "hop<N>", N counted from 1).
var (
	ErrChainEmpty    = errors.New("the chain has no hops")
	ErrChainTooLong  = fmt.Errorf("a chain has at most %d hops", MaxHops)
	ErrAmneziaTwice  = errors.New("Amnezia can be used only once in a chain")
	ErrNotChainable  = errors.New("this hop cannot be reached through another hop")
	ErrHopIncomplete = errors.New("hop has no server")
	ErrGroupSize     = fmt.Errorf("a group has 2 to %d servers", MaxGroup)
	ErrTooWide       = fmt.Errorf("too many paths: groups in a row would need more than %d outbounds", MaxOutbounds)
)

// Outbound tags in the generated config.
const (
	TagAmneziaPrefix = "amz-"
	TagHopPrefix     = "hop" // own servers: hop1, hop2, … by position (never a name or address)
	// TagBalancer is the balancer over the chain's paths when it has a group (D46); its members are the paths'
	// exit outbounds, tagged TagExitPrefix + two digits so no member tag is a prefix of another.
	TagBalancer   = "exit"
	TagExitPrefix = "exit-"
	TagDirect     = "direct"
	TagBlock      = "block"
	TagSocksIn    = "socks-in"
	TagHTTPIn     = "http-in"
	TagTunIn      = "tun-in" // VPN mode (D31)
	// TunName is the tun interface (Linux) / Wintun adapter (Windows) name.
	TunName = "sockmnezia"
	// TagSysProxyIn is the desktop system-proxy port (D30): HTTP on 127.0.0.1 without authentication, because
	// OS proxy settings cannot carry credentials. Only while the system-proxy mode is on; never on a LAN address.
	TagSysProxyIn = "sysproxy-in"
	TagDNSOut     = "dns-out" // VPN mode with DNS-over-HTTPS: answers DNS queries arriving on the tun
	// TagDNSModule is the DNS module's own requests in routing (split DNS, D56): the rule RuleDNSDirect sends
	// those to the direct DNS servers out directly; the rest take the chain as before.
	TagDNSModule = "dns-module"
)

// Inbound is the local proxy.
type Inbound struct {
	Listen    string `json:"listen"`     // default 127.0.0.1; a LAN address only when the user shares on LAN
	SocksPort int    `json:"socks_port"` // 1024-65535
	HTTPPort  int    `json:"http_port"`  // 0 = no HTTP inbound
	User      string `json:"user"`
	Pass      string `json:"pass"`
	UDP       bool   `json:"udp"`
}

// VPN is the system-wide mode (Android VpnService, desktop TUN; D31): Xray's own tun inbound in the same
// instance, next to the SOCKS/HTTP inbounds. The tun file descriptor is handed to Xray by the runner.
type VPN struct {
	MTU int
	// DoH, when set, answers DNS queries arriving on the tun (UDP port 53, any address) with Xray's DNS
	// module over these DNS-over-HTTPS URLs (IP literals, so no bootstrap lookup), sent through the chain.
	// Empty: DNS packets are ordinary traffic and go through the chain like everything else.
	DoH []string
	// DirectDoH (split DNS, D56): DNS-over-HTTPS servers (IP literals) for the names of the routing rules that
	// go direct, reached directly instead of through the chain, so those sites get the addresses meant for
	// where this machine is (and geoip rules see those). Needs DoH. Empty: every name through the chain.
	DirectDoH []string
	// IPv4Only: the DNS module answers only with IPv4 addresses (when the chain may not carry IPv6).
	IPv4Only bool
	// System, on the desktop (TUN mode, D40), has Xray create the interface, its address and the system
	// routes itself; nil on Android, where the VpnService does that and hands over a file descriptor.
	System *SystemTUN
	// NoPorts leaves out the SOCKS and HTTP inbounds while the VPN runs (Android option): even with a password,
	// an open port on 127.0.0.1 tells an app that scans for it that a proxy is installed (D45).
	NoPorts bool
}

// SystemTUN is the desktop TUN: Xray's tun inbound brings the interface up and routes into it, and binds
// its own outbound sockets to the physical interface so they don't loop back (autoOutboundsInterface).
type SystemTUN struct {
	Gateway []string // interface address(es), e.g. 172.19.0.1/30
	Routes  []string // autoSystemRoutingTable, e.g. 0.0.0.0/0 and ::/0
	// DNS is the resolver the system is pointed at, inside Gateway, answered by the DoH module (Windows: the
	// adapter's DNS; Linux: through systemd-resolved when DNSToGateway).
	DNS          []string
	DNSToGateway bool     // Linux: point systemd-resolved at the tun (autoSystemDnsToGateway)
	WFP          []string // Windows: leak filters (autoSystemWfpBlockLeak), e.g. allexceptlan
	// Mark (Linux) is put on every socket Xray opens (SO_MARK), so the TUN service's firewall rules let
	// exactly Xray's own connections leave outside the tun and drop everything else (D40).
	Mark int
}

// Spec is everything Build needs.
type Spec struct {
	VPN      *VPN  // nil: proxy mode only
	Hops     []Hop // phone first, exit last
	Inbound  Inbound
	Routing  routing.Settings
	LogLevel string // debug, info, warning (default), error, none
	// SystemProxyPort, when set, adds the unauthenticated loopback HTTP inbound for the OS proxy settings
	// (desktop, D30). It always listens on 127.0.0.1, whatever Inbound.Listen is.
	SystemProxyPort int
	// Probe checks the paths of a chain with a group (D46); unused without one.
	Probe Probe
}

// Error is a config problem the UI can show next to the field.
type Error struct {
	Field string
	Err   error
}

func (e *Error) Error() string { return e.Field + ": " + e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

func ferr(field, format string, a ...any) error {
	return &Error{Field: field, Err: fmt.Errorf(format, a...)}
}

// ValidateCredential checks a SOCKS5/HTTP username or password: 1-255 bytes (RFC 1929) of printable ASCII
// without spaces, so it survives every client's settings screen and URL form.
func ValidateCredential(s string) error {
	if len(s) == 0 {
		return errors.New("must not be empty")
	}
	if len(s) > 255 {
		return errors.New("at most 255 characters")
	}
	for _, c := range []byte(s) {
		if c < 0x21 || c > 0x7e {
			return errors.New("use printable ASCII characters without spaces")
		}
	}
	return nil
}

// ValidateInbound checks the local proxy settings.
func ValidateInbound(in Inbound) error {
	addr, err := netip.ParseAddr(in.Listen)
	if err != nil {
		return ferr("listen", "not an IP address")
	}
	if addr.IsUnspecified() {
		return ferr("listen", "listening on all interfaces is not allowed; pick one address")
	}
	if !addr.IsLoopback() && !addr.IsPrivate() && !addr.IsLinkLocalUnicast() {
		return ferr("listen", "only loopback or local-network addresses are allowed")
	}
	if in.SocksPort < 1024 || in.SocksPort > 65535 {
		return ferr("socks_port", "use a port between 1024 and 65535")
	}
	if in.HTTPPort != 0 && (in.HTTPPort < 1024 || in.HTTPPort > 65535) {
		return ferr("http_port", "use a port between 1024 and 65535")
	}
	if in.HTTPPort == in.SocksPort {
		return ferr("http_port", "must differ from the SOCKS port")
	}
	if err := ValidateCredential(in.User); err != nil {
		return &Error{Field: "user", Err: err}
	}
	if err := ValidateCredential(in.Pass); err != nil {
		return &Error{Field: "pass", Err: err}
	}
	return nil
}

func clone(v any) any {
	b, _ := json.Marshal(v)
	var out any
	json.Unmarshal(b, &out)
	return out
}

func obj(m map[string]any, k string) map[string]any {
	v, _ := m[k].(map[string]any)
	if v == nil {
		v = map[string]any{}
		m[k] = v
	}
	return v
}

// amneziaOutbounds takes the proxy outbounds of the gateway config, retags them with the amz- prefix,
// keeps their dialerProxy chain and returns them with the head tag (the original "proxy").
func amneziaOutbounds(raw json.RawMessage) ([]map[string]any, string, error) {
	var cfg struct {
		Outbounds []map[string]any `json:"outbounds"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, "", ferr("amnezia", "gateway config is not valid JSON")
	}
	var outs []map[string]any
	head := ""
	for _, o := range cfg.Outbounds {
		p, _ := o["protocol"].(string)
		switch p {
		case "vless", "vmess", "trojan", "shadowsocks":
		default:
			continue // dns-out, freedom, … are not needed and must not become reachable
		}
		tag, _ := o["tag"].(string)
		if tag == "" {
			tag = fmt.Sprintf("out%d", len(outs))
		}
		o = clone(o).(map[string]any)
		delete(o, "proxySettings")
		o["tag"] = TagAmneziaPrefix + tag
		if head == "" || tag == "proxy" {
			head = TagAmneziaPrefix + tag
		}
		outs = append(outs, o)
	}
	if len(outs) == 0 {
		return nil, "", ferr("amnezia", "gateway config has no proxy outbound")
	}
	// Rewrite dialerProxy to the new tags; drop references to outbounds that are gone.
	tags := map[string]bool{}
	for _, o := range outs {
		tags[o["tag"].(string)] = true
	}
	next := map[string]string{}
	for _, o := range outs {
		ss, _ := o["streamSettings"].(map[string]any)
		so, _ := ss["sockopt"].(map[string]any)
		if so == nil {
			continue
		}
		if d, _ := so["dialerProxy"].(string); d != "" {
			nt := TagAmneziaPrefix + d
			if tags[nt] {
				so["dialerProxy"] = nt
				next[o["tag"].(string)] = nt
			} else {
				delete(so, "dialerProxy")
			}
		}
	}
	for start := range next { // a cycle would make Xray dial forever
		seen := map[string]bool{}
		for t := start; t != ""; t = next[t] {
			if seen[t] {
				return nil, "", ferr("amnezia", "gateway config has a dialerProxy cycle")
			}
			seen[t] = true
		}
	}
	// Head first (Xray's default outbound), then the rest in their original order.
	sorted := []map[string]any{}
	for _, o := range outs {
		if o["tag"] == head {
			sorted = append(sorted, o)
		}
	}
	for _, o := range outs {
		if o["tag"] != head {
			sorted = append(sorted, o)
		}
	}
	return sorted, head, nil
}

func ownOutbound(o links.Outbound, tag string) (map[string]any, error) {
	if o == nil {
		return nil, ErrHopIncomplete
	}
	out := clone(map[string]any(o)).(map[string]any)
	delete(out, "proxySettings")
	delete(out, "remarks")
	out["tag"] = tag
	ss := obj(out, "streamSettings")
	so := obj(ss, "sockopt")
	delete(so, "dialerProxy")
	if len(so) == 0 {
		delete(ss, "sockopt")
	}
	if len(ss) == 0 {
		delete(out, "streamSettings")
	}
	return out, nil
}

func dialerProxy(o map[string]any) string {
	ss, _ := o["streamSettings"].(map[string]any)
	so, _ := ss["sockopt"].(map[string]any)
	d, _ := so["dialerProxy"].(string)
	return d
}

func setDialerProxy(o map[string]any, via string) {
	so := obj(obj(o, "streamSettings"), "sockopt")
	so["dialerProxy"] = via
}

// tail follows head's dialerProxy chain to the outbound that is dialed first (the one without dialerProxy).
func tail(byTag map[string]map[string]any, head string) map[string]any {
	seen := map[string]bool{}
	o := byTag[head]
	for o != nil && !seen[o["tag"].(string)] {
		seen[o["tag"].(string)] = true
		next := byTag[dialerProxy(o)]
		if next == nil {
			return o
		}
		o = next
	}
	return o
}

func hopErr(i int, err error) error { return &Error{Field: fmt.Sprintf("hop%d", i+1), Err: err} }

// Outbounds returns the outbound list for a chain, the exit hop's outbounds (Xray's default outbound) first,
// plus the head: the exit outbound's tag, or TagBalancer when a group makes several paths. Hop i+1 is dialed
// through hop i via sockopt.dialerProxy; nothing ever dials around a hop.
func Outbounds(hops []Hop) ([]map[string]any, string, error) {
	outs, heads, _, err := route(hops)
	if err != nil {
		return nil, "", err
	}
	if len(heads) > 1 {
		return outs, TagBalancer, nil
	}
	return outs, heads[0], nil
}

// hopTemplate is one way through a hop: its outbounds and the one later hops are dialed through.
type hopTemplate struct {
	outs []map[string]any
	head string
}

// route builds every path through the chain. A group hop has one template per member; a hop after a group is
// repeated once per path reaching it ("@<n>" tag suffix), because dialerProxy names one outbound, not a
// balancer. With several paths their exit outbounds are renamed TagExitPrefix+NN for the balancer.
func route(hops []Hop) (outs []map[string]any, heads []string, strategy string, err error) {
	switch {
	case len(hops) == 0:
		return nil, nil, "", &Error{Field: "chain", Err: ErrChainEmpty}
	case len(hops) > MaxHops:
		return nil, nil, "", &Error{Field: "chain", Err: ErrChainTooLong}
	}
	var groups [][]map[string]any // per hop, its outbounds
	prev := []string{""}
	amzSeen := false
	total := 0
	for i, h := range hops {
		var tpls []hopTemplate
		set := 0
		for _, ok := range []bool{h.Amnezia != nil, h.Own != nil, len(h.Group) > 0} {
			if ok {
				set++
			}
		}
		switch {
		case set > 1:
			return nil, nil, "", hopErr(i, errors.New("hop has more than one kind"))
		case h.Amnezia != nil:
			if amzSeen {
				return nil, nil, "", hopErr(i, ErrAmneziaTwice)
			}
			amzSeen = true
			o, head, err := amneziaOutbounds(h.Amnezia)
			if err != nil {
				var xe *Error
				if errors.As(err, &xe) {
					xe.Field = fmt.Sprintf("hop%d", i+1)
				}
				return nil, nil, "", err
			}
			tpls = []hopTemplate{{o, head}}
		case h.Own != nil:
			head := fmt.Sprintf("%s%d", TagHopPrefix, i+1)
			o, err := ownOutbound(h.Own, head)
			if err != nil {
				return nil, nil, "", hopErr(i, err)
			}
			tpls = []hopTemplate{{[]map[string]any{o}, head}}
		case len(h.Group) > 0:
			if len(h.Group) < 2 || len(h.Group) > MaxGroup {
				return nil, nil, "", hopErr(i, ErrGroupSize)
			}
			for k, m := range h.Group {
				head := fmt.Sprintf("%s%dm%d", TagHopPrefix, i+1, k+1)
				o, err := ownOutbound(m, head)
				if err != nil {
					return nil, nil, "", hopErr(i, err)
				}
				tpls = append(tpls, hopTemplate{[]map[string]any{o}, head})
			}
			strategy = h.Strategy
		default:
			return nil, nil, "", hopErr(i, ErrHopIncomplete)
		}
		var next []string
		var hopOuts []map[string]any
		for pi, p := range prev {
			for _, t := range tpls {
				if len(prev) > 1 {
					t = retag(t, fmt.Sprintf("@%d", pi+1))
				}
				if p != "" {
					byTag := map[string]map[string]any{}
					for _, o := range t.outs {
						byTag[o["tag"].(string)] = o
					}
					first := tail(byTag, t.head)
					if err := links.CheckChainable(links.Outbound(first)); err != nil {
						return nil, nil, "", hopErr(i, fmt.Errorf("%w: %w", ErrNotChainable, err))
					}
					setDialerProxy(first, p)
				}
				hopOuts = append(hopOuts, t.outs...)
				next = append(next, t.head)
			}
		}
		if total += len(hopOuts); total > MaxOutbounds {
			return nil, nil, "", &Error{Field: "chain", Err: ErrTooWide}
		}
		groups = append(groups, hopOuts)
		prev = next
	}
	if len(prev) > 1 {
		// Nothing dials through the exit outbounds, so they can be renamed for the balancer's selector.
		last := groups[len(groups)-1]
		for n, h := range prev {
			for _, o := range last {
				if o["tag"] == h {
					o["tag"] = fmt.Sprintf("%s%02d", TagExitPrefix, n+1)
				}
			}
			prev[n] = fmt.Sprintf("%s%02d", TagExitPrefix, n+1)
		}
	}
	for i := len(groups) - 1; i >= 0; i-- {
		outs = append(outs, groups[i]...)
	}
	outs = append(outs,
		map[string]any{"tag": TagDirect, "protocol": "freedom"},
		map[string]any{"tag": TagBlock, "protocol": "blackhole"},
	)
	if strategy == "" {
		strategy = StrategyFastest
	}
	return outs, prev, strategy, nil
}

// retag copies a hop's outbounds with suffix added to every tag (and to dialerProxy references among them).
func retag(t hopTemplate, suffix string) hopTemplate {
	own := map[string]bool{}
	for _, o := range t.outs {
		own[o["tag"].(string)] = true
	}
	var c hopTemplate
	for _, o := range t.outs {
		b, _ := json.Marshal(o)
		var cp map[string]any
		json.Unmarshal(b, &cp)
		cp["tag"] = cp["tag"].(string) + suffix
		if d := dialerProxy(cp); own[d] {
			setDialerProxy(cp, d+suffix)
		}
		c.outs = append(c.outs, cp)
	}
	c.head = t.head + suffix
	return c
}

// balance turns rules sending traffic to TagBalancer into balancer rules, adds a final rule sending everything
// else to the balancer (the default outbound is one path only), and returns the balancer. Its fallback is
// always TagBlock: until the first probe, and when every path is down, traffic stops (fail-closed, D46).
func balance(rules []map[string]any, strategy, ns string) ([]map[string]any, map[string]any) {
	for _, r := range rules {
		if r["outboundTag"] == ns+TagBalancer {
			delete(r, "outboundTag")
			r["balancerTag"] = ns + TagBalancer
		}
	}
	rules = append(rules, map[string]any{"network": "tcp,udp", "balancerTag": ns + TagBalancer})
	return rules, map[string]any{
		"tag": ns + TagBalancer, "selector": []any{ns + TagExitPrefix},
		"strategy": map[string]any{"type": strategy}, "fallbackTag": ns + TagBlock,
	}
}

// Hops lists the server addresses a connection passes, from the phone outwards (the last one is the exit).
func Hops(hops []Hop) ([]string, error) {
	outs, heads, _, err := route(hops)
	if err != nil {
		return nil, err
	}
	head := heads[0] // with a group: the first member's path
	byTag := map[string]map[string]any{}
	for _, o := range outs {
		byTag[o["tag"].(string)] = o
	}
	var addrs []string
	seen := map[string]bool{}
	for t := head; t != "" && !seen[t]; t = dialerProxy(byTag[t]) {
		seen[t] = true
		o := byTag[t]
		if o == nil {
			break
		}
		if a := outboundAddress(o); a != "" {
			addrs = append([]string{a}, addrs...)
		}
	}
	return addrs, nil
}

func outboundAddress(o map[string]any) string {
	st, _ := o["settings"].(map[string]any)
	if a, _ := st["address"].(string); a != "" {
		return a
	}
	for _, k := range []string{"vnext", "servers"} {
		if l, _ := st[k].([]any); len(l) > 0 {
			if m, _ := l[0].(map[string]any); m != nil {
				if a, _ := m["address"].(string); a != "" {
					return a
				}
			}
		}
	}
	return ""
}

var logLevels = map[string]bool{"debug": true, "info": true, "warning": true, "error": true, "none": true}

// Build returns the full Xray JSON config.
func Build(s Spec) ([]byte, error) {
	if s.Inbound.Listen == "" {
		s.Inbound.Listen = "127.0.0.1"
	}
	if err := ValidateInbound(s.Inbound); err != nil {
		return nil, err
	}
	if s.Routing.DomainStrategy == "" {
		s.Routing.DomainStrategy = routing.AsIs
	}
	outs, heads, strategy, err := route(s.Hops)
	if err != nil {
		return nil, err
	}
	head := heads[0]
	if len(heads) > 1 {
		head = TagBalancer
	}
	rules, err := s.Routing.Compile(head)
	if err != nil {
		return nil, &Error{Field: "routing", Err: err}
	}
	var balancer, observatory map[string]any
	if head == TagBalancer {
		rules, balancer = balance(rules, strategy, "")
		iv := s.Probe.Interval
		if iv == 0 {
			iv = DefaultProbeInterval
		}
		if iv < 30*time.Second {
			return nil, ferr("probe", "probe interval %v is too short", iv)
		}
		if err := checkProbeURL(s.Probe.URL); err != nil {
			return nil, &Error{Field: "probe", Err: err}
		}
		observatory = map[string]any{
			"subjectSelector": []any{TagExitPrefix},
			"pingConfig": map[string]any{
				// Xray's interval is per sample: a round of ProbeSamples requests takes iv.
				"destination": s.Probe.URL, "interval": (iv / ProbeSamples).String(), "sampling": ProbeSamples,
				"timeout": ProbeTimeout.String(), "httpMethod": "HEAD",
			},
		}
	}
	lvl := s.LogLevel
	if !logLevels[lvl] {
		lvl = "warning"
	}
	in := s.Inbound
	account := []any{map[string]any{"user": in.User, "pass": in.Pass}}
	sniffing := map[string]any{"enabled": true, "destOverride": []any{"http", "tls", "quic"}, "routeOnly": true}
	ports := s.VPN == nil || !s.VPN.NoPorts
	var inbounds []any
	if ports {
		inbounds = append(inbounds, map[string]any{
			"tag": TagSocksIn, "listen": in.Listen, "port": in.SocksPort, "protocol": "socks",
			"settings": map[string]any{"auth": "password", "accounts": account, "udp": in.UDP, "ip": in.Listen},
			"sniffing": sniffing,
		})
	}
	var dnsCfg map[string]any
	if v := s.VPN; v != nil {
		mtu := v.MTU
		if mtu == 0 {
			mtu = 1500
		}
		if mtu < 1280 || mtu > 9000 {
			return nil, ferr("vpn", "MTU %d out of range (1280-9000)", mtu)
		}
		tun := map[string]any{"name": TunName, "mtu": mtu}
		if sys := v.System; sys != nil {
			if len(sys.Gateway) == 0 || len(sys.Routes) == 0 {
				return nil, ferr("vpn", "system TUN needs an address and routes")
			}
			if len(v.DoH) == 0 && (sys.DNSToGateway || len(sys.DNS) > 0) {
				return nil, ferr("vpn", "the system resolver can only point at the TUN with DNS-over-HTTPS")
			}
			tun["gateway"] = sys.Gateway
			tun["autoSystemRoutingTable"] = sys.Routes
			tun["autoOutboundsInterface"] = "auto"
			if len(sys.DNS) > 0 {
				tun["dns"] = sys.DNS
			}
			if sys.DNSToGateway {
				tun["autoSystemDnsToGateway"] = true
			}
			if len(sys.WFP) > 0 {
				tun["autoSystemWfpBlockLeak"] = sys.WFP
			}
			if sys.Mark != 0 {
				for _, o := range outs {
					obj(obj(o, "streamSettings"), "sockopt")["mark"] = sys.Mark
				}
			}
		}
		inbounds = append(inbounds, map[string]any{
			"tag": TagTunIn, "protocol": "tun",
			"settings": tun,
			"sniffing": sniffing,
		})
		if len(v.DoH) > 0 {
			var servers []any
			for _, u := range v.DoH {
				pu, err := url.Parse(u)
				if err != nil || pu.Scheme != "https" {
					return nil, ferr("vpn", "DNS-over-HTTPS server %q must be an https:// URL", u)
				}
				if _, err := netip.ParseAddr(pu.Hostname()); err != nil {
					return nil, ferr("vpn", "DNS-over-HTTPS server %q must use an IP address", u)
				}
				servers = append(servers, u)
			}
			var directIPs []any
			if domains := directDomains(s.Routing); len(v.DirectDoH) > 0 && len(domains) > 0 {
				var split []any
				for _, u := range v.DirectDoH {
					ip, err := dohIP(u)
					if err != nil {
						return nil, ferr("vpn", "direct %v", err)
					}
					// skipFallback: asked only for these names, never as a fallback for the others.
					split = append(split, map[string]any{"address": u, "domains": domains, "skipFallback": true})
					directIPs = append(directIPs, ip.String())
				}
				servers = append(split, servers...)
			}
			qs := "UseIP"
			if v.IPv4Only {
				qs = "UseIPv4"
			}
			dnsCfg = map[string]any{"servers": servers, "queryStrategy": qs}
			if len(directIPs) > 0 {
				dnsCfg["tag"] = TagDNSModule
				rules = append([]map[string]any{directDNSRule(directIPs)}, rules...)
			}
			outs = append(outs, map[string]any{"tag": TagDNSOut, "protocol": "dns"})
			// First, even before the locked rules: DNS from the tun goes to Xray's DNS module, which resolves over
			// DoH through the chain (the module's own requests use the default outbound, the chain head). The
			// desktop points the system resolver at an address inside the tun's private gateway range, which the
			// locked private-address block would otherwise drop, leaving no name resolution at all. The module
			// answers queries itself (others are refused), so nothing reaches the address asked.
			rules = append([]map[string]any{dnsRule()}, rules...)
		}
	}
	if in.HTTPPort != 0 && ports {
		inbounds = append(inbounds, map[string]any{
			"tag": TagHTTPIn, "listen": in.Listen, "port": in.HTTPPort, "protocol": "http",
			"settings": map[string]any{"accounts": account, "allowTransparent": false},
			"sniffing": sniffing,
		})
	}
	if p := s.SystemProxyPort; p != 0 {
		if p < 1024 || p > 65535 {
			return nil, ferr("system_proxy_port", "port %d out of range (1024-65535)", p)
		}
		if p == in.SocksPort || p == in.HTTPPort {
			return nil, ferr("system_proxy_port", "port %d is already used by the proxy", p)
		}
		inbounds = append(inbounds, map[string]any{
			"tag": TagSysProxyIn, "listen": "127.0.0.1", "port": p, "protocol": "http",
			"settings": map[string]any{"allowTransparent": false},
			"sniffing": sniffing,
		})
	}
	cfg := map[string]any{
		"log":      map[string]any{"loglevel": lvl, "access": "none", "dnsLog": false},
		"inbounds": inbounds,
		"outbounds": func() []any {
			l := make([]any, len(outs))
			for i, o := range outs {
				l[i] = o
			}
			return l
		}(),
		"routing": func() map[string]any {
			r := map[string]any{"domainStrategy": s.Routing.DomainStrategy, "rules": rules}
			if balancer != nil {
				r["balancers"] = []any{balancer}
			}
			return r
		}(),
		"policy": map[string]any{
			"levels": map[string]any{"0": map[string]any{"handshake": 4, "connIdle": 300, "uplinkOnly": 1, "downlinkOnly": 1,
				"statsUserUplink": false, "statsUserDownlink": false}},
			// Outbound counters too: traffic sent directly (the direct outbound) for the statistics.
			"system": map[string]any{"statsInboundUplink": true, "statsInboundDownlink": true, "statsOutboundUplink": true, "statsOutboundDownlink": true},
		},
		// In-process counters only; there is no API inbound to read them from outside.
		"stats": map[string]any{},
	}
	if dnsCfg != nil {
		cfg["dns"] = dnsCfg
	}
	if observatory != nil {
		cfg["burstObservatory"] = observatory
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := Audit(b); err != nil {
		return nil, fmt.Errorf("internal: generated config failed the audit: %w", err)
	}
	return b, nil
}

var dialerSeq atomic.Uint64

// BuildDialer returns a config with no inbounds whose only route is the given chain; used for in-process
// requests (connection check, location ping, gateway fetch through earlier hops) with no listening port.
// Its tags get a unique prefix ("t<N>-"): Xray resolves dialerProxy through one process-wide registry of
// live instances (see runner), so a temporary instance must not reuse the running proxy's tags.
func BuildDialer(hops []Hop) ([]byte, error) {
	outs, heads, _, err := route(hops)
	if err != nil {
		return nil, err
	}
	head := heads[0]
	if len(heads) > 1 {
		head = TagBalancer
	}
	ns := fmt.Sprintf("t%d-", dialerSeq.Add(1))
	for _, o := range outs {
		o["tag"] = ns + o["tag"].(string)
		if d := dialerProxy(o); d != "" {
			setDialerProxy(o, ns+d)
		}
	}
	head = ns + head
	rules, _ := routing.Default().Compile(head)
	for _, r := range rules {
		if t, _ := r["outboundTag"].(string); t != "" && !strings.HasPrefix(t, ns) {
			r["outboundTag"] = ns + t
		}
	}
	rt := map[string]any{"domainStrategy": routing.AsIs}
	if len(heads) > 1 {
		// A one-off request has no time to wait for probes: any path (a dead one just fails the request). No
		// fallback tag: Xray's random strategy then needs no observatory (with one it requires the feature,
		// and an instance without probes refuses to start), and it always picks one of the paths, never
		// anything else. Tests try each path separately (Paths).
		var b map[string]any
		rules, b = balance(rules, StrategyAnyLive, ns)
		delete(b, "fallbackTag")
		rt["balancers"] = []any{b}
	}
	rt["rules"] = rules
	l := make([]any, len(outs))
	for i, o := range outs {
		l[i] = o
	}
	return json.Marshal(map[string]any{
		"log":       map[string]any{"loglevel": "warning", "access": "none"},
		"outbounds": l,
		"routing":   rt,
	})
}

// Paths expands the groups in hops into every single-server path, in order (the first member of each group
// first). Hops without groups give themselves. At most MaxOutbounds paths (ErrTooWide).
func Paths(hops []Hop) ([][]Hop, error) {
	paths := [][]Hop{nil}
	for _, h := range hops {
		if len(h.Group) == 0 {
			for i := range paths {
				paths[i] = append(paths[i], h)
			}
			continue
		}
		var next [][]Hop
		for _, p := range paths {
			for _, m := range h.Group {
				next = append(next, append(append([]Hop(nil), p...), OwnHop(m)))
			}
		}
		if len(next) > MaxOutbounds {
			return nil, &Error{Field: "chain", Err: ErrTooWide}
		}
		paths = next
	}
	return paths, nil
}

// checkProbeURL accepts an https:// URL to a public host (the exit-IP check URL, D46): never a LAN or loopback
// address, which would let probes reach the local network.
func checkProbeURL(u string) error {
	pu, err := url.Parse(u)
	if err != nil || pu.Scheme != "https" || pu.Hostname() == "" {
		return fmt.Errorf("probe URL %q must be an https:// URL", u)
	}
	h := pu.Hostname()
	if a, err := netip.ParseAddr(h); err == nil && (!a.IsGlobalUnicast() || a.IsPrivate()) {
		return fmt.Errorf("probe URL %q must not point at a local address", u)
	}
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") {
		return fmt.Errorf("probe URL %q must not point at a local address", u)
	}
	return nil
}

// Audit re-checks a generated config against the security policy (defence in depth, also used in tests).
func Audit(cfg []byte) error {
	var c map[string]any
	if err := json.Unmarshal(cfg, &c); err != nil {
		return err
	}
	ins, _ := c["inbounds"].([]any)
	tuns := 0
	for _, x := range ins {
		if in, _ := x.(map[string]any); in["protocol"] == "tun" {
			tuns++
			if in["tag"] != TagTunIn || in["listen"] != nil || in["port"] != nil {
				return errors.New("unexpected tun inbound")
			}
			st, _ := in["settings"].(map[string]any)
			if st["name"] != TunName {
				return errors.New("unexpected tun interface name")
			}
			for k := range st {
				switch k {
				case "name", "mtu", "gateway", "dns", "autoSystemRoutingTable", "autoOutboundsInterface",
					"autoSystemDnsToGateway", "autoSystemWfpBlockLeak":
				default:
					return fmt.Errorf("tun setting %q is not allowed", k)
				}
			}
			if o, ok := st["autoOutboundsInterface"]; ok && o != "auto" {
				return errors.New("tun outbounds must be bound to the default interface")
			}
		}
	}
	vpn := tuns == 1
	if tuns > 1 {
		return errors.New("more than one tun inbound")
	}
	for k, v := range c {
		switch k {
		case "log":
			// Never a file: the desktop TUN service runs configs with administrator rights (D40).
			l, _ := v.(map[string]any)
			for lk, lv := range l {
				switch lk {
				case "loglevel", "dnsLog":
				case "access", "error":
					if lv != "none" && lv != "" {
						return fmt.Errorf("log %s file is not allowed", lk)
					}
				default:
					return fmt.Errorf("log setting %q is not allowed", lk)
				}
			}
		case "inbounds", "outbounds", "routing", "policy", "stats":
		case "burstObservatory": // group probes (D46): only these settings, to a public https URL
			b, _ := v.(map[string]any)
			for bk := range b {
				if bk != "subjectSelector" && bk != "pingConfig" {
					return fmt.Errorf("burstObservatory setting %q is not allowed", bk)
				}
			}
			pc, _ := b["pingConfig"].(map[string]any)
			for pk := range pc {
				switch pk {
				case "destination", "interval", "sampling", "timeout", "httpMethod":
				default:
					return fmt.Errorf("pingConfig setting %q is not allowed", pk)
				}
			}
			d, _ := pc["destination"].(string)
			if err := checkProbeURL(d); err != nil {
				return err
			}
			if err := auditSelector(b["subjectSelector"], c); err != nil {
				return err
			}
		case "dns": // only in VPN mode, and only DNS-over-HTTPS to IP addresses (never the local resolver)
			if !vpn {
				return errors.New(`top-level "dns" outside VPN mode`)
			}
			d, _ := v.(map[string]any)
			for dk, dv := range d {
				switch dk {
				case "servers":
				case "queryStrategy":
					if dv != "UseIP" && dv != "UseIPv4" {
						return fmt.Errorf("dns queryStrategy %v is not allowed", dv)
					}
				case "tag":
					if dv != TagDNSModule {
						return fmt.Errorf("dns tag %v is not allowed", dv)
					}
				default:
					return fmt.Errorf("dns setting %q is not allowed", dk)
				}
			}
			srv, _ := d["servers"].([]any)
			if len(srv) == 0 {
				return errors.New("dns without servers would use the local resolver")
			}
			fallback := 0
			for _, x := range srv {
				u, ok := x.(string)
				if m, isObj := x.(map[string]any); isObj {
					// A split DNS server (D56): only for the listed names, never a fallback for the others.
					for mk := range m {
						if mk != "address" && mk != "domains" && mk != "skipFallback" {
							return fmt.Errorf("dns server setting %q is not allowed", mk)
						}
					}
					if dl, _ := m["domains"].([]any); len(dl) == 0 || m["skipFallback"] != true {
						return errors.New("a dns server with its own names must list them and skip the fallback")
					}
					u, ok = m["address"].(string)
				} else {
					fallback++
				}
				if !ok {
					return fmt.Errorf("dns server %v is not DNS-over-HTTPS", x)
				}
				pu, err := url.Parse(u)
				if err != nil || pu.Scheme != "https" {
					return fmt.Errorf("dns server %v is not DNS-over-HTTPS", x)
				}
				if _, err := netip.ParseAddr(pu.Hostname()); err != nil {
					return fmt.Errorf("dns server %v needs a bootstrap lookup", x)
				}
			}
			if fallback == 0 {
				return errors.New("dns needs a server for the names no split server lists")
			}
		default:
			return fmt.Errorf("top-level %q is not allowed", k)
		}
	}
	sysProxies := 0
	for _, x := range ins {
		in, _ := x.(map[string]any)
		if in["tag"] != TagSysProxyIn {
			continue
		}
		// The one inbound allowed without authentication: HTTP, IPv4 loopback only (D30).
		sysProxies++
		if in["protocol"] != "http" || in["listen"] != "127.0.0.1" {
			return errors.New("system-proxy inbound must be HTTP on 127.0.0.1")
		}
	}
	if sysProxies > 1 {
		return errors.New("more than one system-proxy inbound")
	}
	// A VPN may run without proxy ports (VPN.NoPorts, D45); otherwise the SOCKS port, and maybe HTTP, is there.
	minPorts := 1
	if vpn {
		minPorts = 0
	}
	if n := len(ins) - tuns - sysProxies; n < minPorts || n > 2 {
		return errors.New("expected 1-2 proxy inbounds (0-2 in a VPN)")
	}
	for _, x := range ins {
		in, _ := x.(map[string]any)
		p, _ := in["protocol"].(string)
		if p == "tun" || in["tag"] == TagSysProxyIn {
			continue
		}
		if p != "socks" && p != "http" {
			return fmt.Errorf("inbound protocol %q is not allowed", p)
		}
		l, _ := in["listen"].(string)
		a, err := netip.ParseAddr(l)
		if err != nil || a.IsUnspecified() {
			return fmt.Errorf("inbound listen %q is not allowed", l)
		}
		st, _ := in["settings"].(map[string]any)
		acc, _ := st["accounts"].([]any)
		if len(acc) == 0 || (p == "socks" && st["auth"] != "password") {
			return errors.New("inbound without authentication")
		}
	}
	rt, _ := c["routing"].(map[string]any)
	rules, _ := rt["rules"].([]any)
	// Only the DNS rule may come before the locked ones, and only in VPN mode with the DNS module.
	if len(rules) > 0 && isDNSRule(rules[0]) {
		if !vpn || c["dns"] == nil {
			return errors.New("DNS rule outside VPN mode with DNS-over-HTTPS")
		}
		rules = rules[1:]
		// Then maybe the split DNS rule (D56): only the DNS module's own requests, only to its split servers,
		// only out directly.
		if len(rules) > 0 && isDirectDNSRule(rules[0]) {
			if err := auditDirectDNSRule(rules[0], c["dns"]); err != nil {
				return err
			}
			rules = rules[1:]
		}
	}
	if len(rules) < len(routing.Locked()) {
		return errors.New("locked rules missing")
	}
	for i, want := range routing.Locked() {
		r, _ := rules[i].(map[string]any)
		if r["outboundTag"] != TagBlock || r["ruleTag"] != want.ID {
			return errors.New("locked rules are not first")
		}
	}
	outs, _ := c["outbounds"].([]any)
	if len(outs) == 0 {
		return errors.New("no outbounds")
	}
	// Balancers (groups, D46): fallback only to block, members only proxy outbounds, and every balancerTag in
	// a rule names one of them.
	balancers := map[string]bool{}
	bl, _ := rt["balancers"].([]any)
	for _, x := range bl {
		b, _ := x.(map[string]any)
		for bk := range b {
			switch bk {
			case "tag", "selector", "strategy", "fallbackTag":
			default:
				return fmt.Errorf("balancer setting %q is not allowed", bk)
			}
		}
		if b["fallbackTag"] != TagBlock {
			return errors.New("a balancer must fall back to block (fail-closed)")
		}
		st, _ := b["strategy"].(map[string]any)
		if t := st["type"]; t != StrategyFastest && t != StrategyAnyLive && t != StrategyPriority {
			return fmt.Errorf("balancer strategy %v is not allowed", t)
		}
		if err := auditSelector(b["selector"], c); err != nil {
			return err
		}
		tag, _ := b["tag"].(string)
		balancers[tag] = true
	}
	if len(bl) > 0 && c["burstObservatory"] == nil {
		return errors.New("a balancer without probes would never find a live path")
	}
	for _, x := range rules {
		r, _ := x.(map[string]any)
		if bt, ok := r["balancerTag"]; ok {
			if t, _ := bt.(string); !balancers[t] || r["outboundTag"] != nil {
				return fmt.Errorf("rule to unknown balancer %v", bt)
			}
		}
	}
	first, _ := outs[0].(map[string]any)
	if p := first["protocol"]; p == "freedom" || p == "blackhole" {
		return errors.New("default outbound must be the proxy chain (fail-closed)")
	}
	for _, x := range outs {
		o, _ := x.(map[string]any)
		switch o["protocol"] {
		case "vless", "vmess", "trojan", "shadowsocks", "socks", "http", "freedom", "blackhole":
		case "dns":
			if !vpn || o["tag"] != TagDNSOut || c["dns"] == nil {
				return errors.New("dns outbound outside VPN mode with DNS-over-HTTPS")
			}
		default:
			return fmt.Errorf("outbound protocol %v is not allowed", o["protocol"])
		}
		if o["protocol"] == "freedom" && o["tag"] != TagDirect {
			return errors.New("unexpected freedom outbound")
		}
	}
	return nil
}

// HasTun reports whether cfg has the tun inbound (the desktop TUN service runs nothing else, D40).
func HasTun(cfg []byte) bool {
	var c struct {
		Inbounds []struct {
			Protocol string `json:"protocol"`
		} `json:"inbounds"`
	}
	if json.Unmarshal(cfg, &c) != nil {
		return false
	}
	for _, in := range c.Inbounds {
		if in.Protocol == "tun" {
			return true
		}
	}
	return false
}

// RuleDNS tags the rule that sends DNS from the tun to the DNS module (VPN mode with DNS-over-HTTPS).
const RuleDNS = "vpn-dns"

// RuleDNSDirect tags the rule that sends the DNS module's requests to the direct DNS servers out directly.
const RuleDNSDirect = "vpn-dns-direct"

func directDNSRule(ips []any) map[string]any {
	return map[string]any{"type": "field", "ruleTag": RuleDNSDirect, "inboundTag": []any{TagDNSModule}, "ip": ips, "outboundTag": TagDirect}
}

// dohIP is the IP address of a DNS-over-HTTPS URL (https, IP literal: no bootstrap lookup).
func dohIP(u string) (netip.Addr, error) {
	pu, err := url.Parse(u)
	if err != nil || pu.Scheme != "https" {
		return netip.Addr{}, fmt.Errorf("DNS-over-HTTPS server %q must be an https:// URL", u)
	}
	a, err := netip.ParseAddr(pu.Hostname())
	if err != nil {
		return netip.Addr{}, fmt.Errorf("DNS-over-HTTPS server %q must use an IP address", u)
	}
	return a, nil
}

// directDomains: the domains of the enabled rules that go direct (negated entries left out), for split DNS.
func directDomains(rs routing.Settings) []any {
	seen := map[string]bool{}
	var out []any
	for _, r := range rs.Rules {
		if !r.IsEnabled() || r.Locked || r.OutboundTag != routing.OutDirect {
			continue
		}
		for _, d := range r.Domain {
			if d = strings.TrimSpace(d); d != "" && !strings.HasPrefix(d, "!") && !seen[d] {
				seen[d] = true
				out = append(out, d)
			}
		}
	}
	return out
}

// isDirectDNSRule: r is a direct DNS rule (directDNSRule, any IP addresses).
func isDirectDNSRule(r any) bool {
	m, _ := r.(map[string]any)
	return m != nil && m["ruleTag"] == RuleDNSDirect
}

func dnsRule() map[string]any {
	return map[string]any{"type": "field", "ruleTag": RuleDNS, "inboundTag": []any{TagTunIn}, "network": "udp", "port": "53", "outboundTag": TagDNSOut}
}

// auditDirectDNSRule: the rule is exactly directDNSRule for the addresses of the split servers in dns.
func auditDirectDNSRule(r any, dns any) error {
	split := map[string]bool{}
	d, _ := dns.(map[string]any)
	for _, x := range anyList(d["servers"]) {
		if m, ok := x.(map[string]any); ok {
			u, _ := m["address"].(string)
			if a, err := dohIP(u); err == nil {
				split[a.String()] = true
			}
		}
	}
	if d["tag"] != TagDNSModule || len(split) == 0 {
		return errors.New("split DNS rule without split DNS servers")
	}
	m, _ := r.(map[string]any)
	ips := anyList(m["ip"])
	for _, x := range ips {
		if s, _ := x.(string); !split[s] {
			return fmt.Errorf("split DNS rule to %v, not a split DNS server", x)
		}
	}
	a, _ := json.Marshal(m)
	b, _ := json.Marshal(directDNSRule(ips))
	if len(ips) == 0 || string(a) != string(b) {
		return errors.New("split DNS rule is not the expected one")
	}
	return nil
}

// isDNSRule reports whether r is exactly dnsRule (after a JSON round trip).
func isDNSRule(r any) bool {
	a, _ := json.Marshal(r)
	b, _ := json.Marshal(dnsRule())
	return string(a) == string(b)
}

// BlockAll returns cfg with every connection blocked (after the locked rules, which block too): what the
// desktop TUN service runs while TUN mode is chosen but the proxy is stopped, so the tun and its routes stay
// and nothing leaves around them (fail-closed, D40). Inbounds and outbounds stay, so it passes the audit.
func BlockAll(cfg []byte) ([]byte, error) {
	var c map[string]any
	if err := json.Unmarshal(cfg, &c); err != nil {
		return nil, err
	}
	rt, _ := c["routing"].(map[string]any)
	if rt == nil {
		return nil, errors.New("no routing")
	}
	rules, _ := rt["rules"].([]any)
	if len(rules) > 0 && isDNSRule(rules[0]) {
		rules = rules[1:] // the DNS module is removed below
		if len(rules) > 0 && isDirectDNSRule(rules[0]) {
			rules = rules[1:]
		}
	}
	n := len(routing.Locked())
	if len(rules) < n {
		return nil, errors.New("locked rules missing")
	}
	rt["rules"] = append(append([]any{}, rules[:n]...), map[string]any{"type": "field", "network": "tcp,udp", "outboundTag": TagBlock})
	delete(c, "dns")
	var outs []any
	for _, x := range c["outbounds"].([]any) {
		if o, _ := x.(map[string]any); o["tag"] != TagDNSOut {
			outs = append(outs, x)
		}
	}
	c["outbounds"] = outs
	return json.Marshal(c)
}

// auditSelector checks a balancer or observatory selector (tag prefixes): it must match at least one outbound,
// and only proxy outbounds, never direct, block or dns.
func auditSelector(sel any, c map[string]any) error {
	l, _ := sel.([]any)
	if len(l) == 0 {
		return errors.New("empty selector")
	}
	outs, _ := c["outbounds"].([]any)
	for _, x := range l {
		p, _ := x.(string)
		if p == "" {
			return errors.New("empty selector prefix")
		}
		n := 0
		for _, y := range outs {
			o, _ := y.(map[string]any)
			t, _ := o["tag"].(string)
			if !strings.HasPrefix(t, p) {
				continue
			}
			switch o["protocol"] {
			case "freedom", "blackhole", "dns":
				return fmt.Errorf("selector %q reaches %s", p, t)
			}
			n++
		}
		if n == 0 {
			return fmt.Errorf("selector %q matches no outbound", p)
		}
	}
	return nil
}
