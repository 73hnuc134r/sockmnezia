package xrayconf

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/nuc134r/sockmnezia/core/routing"
)

// D56: names of the rules that go direct are looked up by direct DNS servers, reached directly; everything else
// through the chain. The audit accepts exactly that and nothing wider.
func TestSplitDNS(t *testing.T) {
	sys := &SystemTUN{Gateway: []string{"172.19.0.1/30"}, Routes: []string{"0.0.0.0/1", "128.0.0.0/1"}, Mark: 0x534d58}
	off := false
	rules := routing.Settings{DomainStrategy: routing.AsIs, Rules: []routing.Rule{
		{Domain: []string{"domain:example.ru", "keyword:example"}, OutboundTag: routing.OutDirect},
		{Domain: []string{"domain:example.net"}, OutboundTag: routing.OutProxy},
		{Domain: []string{"domain:disabled.example"}, OutboundTag: routing.OutDirect, Enabled: &off},
		{Domain: []string{"domain:example.ru", "full:www.example.org"}, OutboundTag: routing.OutDirect},
	}}
	spec := func(v *VPN) Spec {
		return Spec{Hops: []Hop{OwnHop(own(t, vpsLink))}, Inbound: goodIn, Routing: rules, VPN: v}
	}
	b, err := Build(spec(&VPN{DoH: []string{"https://1.1.1.1/dns-query"}, DirectDoH: []string{"https://192.0.2.53/dns-query"}, IPv4Only: true, System: sys}))
	if err != nil {
		t.Fatal(err)
	}
	if err := Audit(b); err != nil {
		t.Fatalf("audit: %v", err)
	}
	var m map[string]any
	json.Unmarshal(b, &m)
	d := m["dns"].(map[string]any)
	if d["tag"] != TagDNSModule || d["queryStrategy"] != "UseIPv4" {
		t.Fatalf("dns: %v", d)
	}
	srv := d["servers"].([]any)
	first, _ := srv[0].(map[string]any)
	if len(srv) != 2 || first["address"] != "https://192.0.2.53/dns-query" || first["skipFallback"] != true || srv[1] != "https://1.1.1.1/dns-query" {
		t.Fatalf("servers: %v", srv)
	}
	got, _ := json.Marshal(first["domains"])
	if string(got) != `["domain:example.ru","keyword:example","full:www.example.org"]` {
		t.Errorf("direct names: %s", got)
	}
	rs := m["routing"].(map[string]any)["rules"].([]any)
	if !isDNSRule(rs[0]) || !isDirectDNSRule(rs[1]) {
		t.Fatalf("first rules: %v %v", rs[0], rs[1])
	}
	if ip := rs[1].(map[string]any)["ip"].([]any); len(ip) != 1 || ip[0] != "192.0.2.53" || rs[1].(map[string]any)["outboundTag"] != TagDirect {
		t.Errorf("split rule: %v", rs[1])
	}
	blocked, err := BlockAll(b)
	if err != nil || Audit(blocked) != nil || strings.Contains(string(blocked), RuleDNSDirect) {
		t.Errorf("block all: %v %v", err, Audit(blocked))
	}

	// Without direct rules (or servers) nothing is split; without IPv4Only answers have both versions.
	plain, _ := Build(Spec{Hops: []Hop{OwnHop(own(t, vpsLink))}, Inbound: goodIn, VPN: &VPN{DoH: []string{"https://1.1.1.1/dns-query"}, DirectDoH: []string{"https://192.0.2.53/dns-query"}, System: sys}})
	if strings.Contains(string(plain), RuleDNSDirect) || strings.Contains(string(plain), TagDNSModule) || !strings.Contains(string(plain), `"UseIP"`) {
		t.Errorf("unsplit config: %s", plain)
	}
	if _, err := Build(spec(&VPN{DoH: []string{"https://1.1.1.1/dns-query"}, DirectDoH: []string{"https://dns.example/q"}, System: sys})); err == nil {
		t.Error("direct DNS server by name accepted")
	}

	mutate := func(f func(m map[string]any)) []byte {
		var m map[string]any
		json.Unmarshal(b, &m)
		f(m)
		out, _ := json.Marshal(m)
		return out
	}
	rulesOf := func(m map[string]any) []any { return m["routing"].(map[string]any)["rules"].([]any) }
	dnsOf := func(m map[string]any) map[string]any { return m["dns"].(map[string]any) }
	for name, cfg := range map[string][]byte{
		"split rule to another address": mutate(func(m map[string]any) { rulesOf(m)[1].(map[string]any)["ip"] = []any{"203.0.113.9"} }),
		"split rule for all traffic":    mutate(func(m map[string]any) { delete(rulesOf(m)[1].(map[string]any), "inboundTag") }),
		"split rule through a proxy":    mutate(func(m map[string]any) { rulesOf(m)[1].(map[string]any)["outboundTag"] = "hop1" }),
		"split server as fallback":      mutate(func(m map[string]any) { delete(dnsOf(m)["servers"].([]any)[0].(map[string]any), "skipFallback") }),
		"only split servers":            mutate(func(m map[string]any) { dnsOf(m)["servers"] = dnsOf(m)["servers"].([]any)[:1] }),
		"other dns tag":                 mutate(func(m map[string]any) { dnsOf(m)["tag"] = "x" }),
		"dns hosts":                     mutate(func(m map[string]any) { dnsOf(m)["hosts"] = map[string]any{"full:example.com": "203.0.113.1"} }),
		"local resolver":                mutate(func(m map[string]any) { dnsOf(m)["servers"] = []any{"localhost"} }),
		"split rule without dns rule":   mutate(func(m map[string]any) { rs := rulesOf(m); m["routing"].(map[string]any)["rules"] = rs[1:] }),
	} {
		if Audit(cfg) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
