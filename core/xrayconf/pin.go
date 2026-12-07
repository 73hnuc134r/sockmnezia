package xrayconf

import (
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"sort"
)

// Pinning first-hop server names (desktop TUN on Linux, D55). In TUN mode every lookup the system makes goes
// into the tun: systemd-resolved is pointed at it, and without resolved the default route is the tun. Xray's
// own lookup of the server it connects to would then go into the tunnel it is trying to build (or, sent around
// it, be dropped by the kill switch), so a chain whose first server is given by name never connects and the
// fail-closed TUN cuts the whole machine off. The TUN service resolves those names itself, outside the tun,
// and pins the answers in the config: a static hosts entry in Xray's DNS module, used through the outbound's
// domainStrategy. Only outbounds Xray dials directly are pinned; later hops are reached through the chain and
// resolved by the server before them, as without TUN.

// DirectServerHosts lists the server names (not IP addresses) of the outbounds Xray dials directly: proxy
// outbounds without a dialerProxy, so the first hop of a chain and every member of a first-hop group.
func DirectServerHosts(cfg []byte) ([]string, error) {
	var c map[string]any
	if err := json.Unmarshal(cfg, &c); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, x := range anyList(c["outbounds"]) {
		o, _ := x.(map[string]any)
		for _, h := range directHosts(o) {
			seen[h] = true
		}
	}
	out := make([]string, 0, len(seen))
	for h := range seen {
		out = append(out, h)
	}
	sort.Strings(out)
	return out, nil
}

// PinHosts returns cfg with the given names answered by Xray's DNS module from these addresses (no query),
// and every direct outbound to such a name resolving through it. Addresses must be all IPv4 or all IPv6 per
// name. Names not in pins are left alone.
func PinHosts(cfg []byte, pins map[string][]netip.Addr) ([]byte, error) {
	if len(pins) == 0 {
		return cfg, nil
	}
	var c map[string]any
	if err := json.Unmarshal(cfg, &c); err != nil {
		return nil, err
	}
	hosts := map[string]any{}
	strategy := map[string]string{}
	for h, addrs := range pins {
		if len(addrs) == 0 {
			continue
		}
		v4 := addrs[0].Is4()
		var l []any
		for _, a := range addrs {
			if a.Is4() != v4 {
				return nil, errors.New("pinned addresses of one name must be one IP version")
			}
			l = append(l, a.String())
		}
		hosts["full:"+h] = l
		strategy[h] = map[bool]string{true: "UseIPv4", false: "UseIPv6"}[v4]
	}
	pinned := false
	for _, x := range anyList(c["outbounds"]) {
		o, _ := x.(map[string]any)
		hs := directHosts(o)
		if len(hs) == 0 {
			continue
		}
		s := strategy[hs[0]]
		for _, h := range hs[1:] {
			if strategy[h] != s {
				s = "" // servers of one outbound with different pins: leave it alone
			}
		}
		if s == "" {
			continue
		}
		obj(obj(o, "streamSettings"), "sockopt")["domainStrategy"] = s
		pinned = true
	}
	if !pinned {
		return cfg, nil
	}
	d := obj(c, "dns")
	if old, _ := d["hosts"].(map[string]any); old != nil {
		for k, v := range hosts {
			old[k] = v
		}
	} else {
		d["hosts"] = hosts
	}
	return json.Marshal(c)
}

// directHosts: the server names o connects to when Xray dials it directly (none for other outbounds).
func directHosts(o map[string]any) []string {
	switch o["protocol"] {
	case "vless", "vmess", "trojan", "shadowsocks", "socks", "http", "hysteria", "wireguard":
	default:
		return nil
	}
	if ss, _ := o["streamSettings"].(map[string]any); ss != nil {
		if so, _ := ss["sockopt"].(map[string]any); so != nil && so["dialerProxy"] != nil {
			return nil
		}
	}
	if ps, _ := o["proxySettings"].(map[string]any); ps != nil && ps["tag"] != nil {
		return nil
	}
	set, _ := o["settings"].(map[string]any)
	var out []string
	add := func(v any) {
		s, _ := v.(string)
		if s == "" {
			return
		}
		if _, err := netip.ParseAddr(s); err == nil {
			return
		}
		out = append(out, s)
	}
	add(set["address"])
	for _, k := range []string{"vnext", "servers", "peers"} {
		for _, x := range anyList(set[k]) {
			if m, _ := x.(map[string]any); m != nil {
				add(m["address"])
				if ep, _ := m["endpoint"].(string); ep != "" { // wireguard peers: host:port
					if h, _, err := net.SplitHostPort(ep); err == nil {
						add(h)
					}
				}
			}
		}
	}
	return out
}

func anyList(v any) []any { l, _ := v.([]any); return l }
