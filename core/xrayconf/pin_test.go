package xrayconf

import (
	"encoding/json"
	"net/netip"
	"strings"
	"testing"

	"github.com/nuc134r/sockmnezia/core/links"
)

// D55: the TUN service pins the names of the servers Xray dials directly; later hops stay with the chain.
func TestPinHosts(t *testing.T) {
	second := strings.Replace(vpsLink, "vps.example.com", "exit.example.org", 1)
	sys := &SystemTUN{Gateway: []string{"172.19.0.1/30"}, Routes: []string{"0.0.0.0/0"}, Mark: 0x534d58}
	b, err := Build(Spec{Hops: []Hop{OwnHop(own(t, vpsLink)), OwnHop(own(t, second))}, Inbound: goodIn,
		VPN: &VPN{DoH: []string{"https://1.1.1.1/dns-query"}, System: sys}})
	if err != nil {
		t.Fatal(err)
	}
	hosts, err := DirectServerHosts(b)
	if err != nil || len(hosts) != 1 || hosts[0] != "vps.example.com" {
		t.Fatalf("direct hosts: %v %v", hosts, err)
	}

	p, err := PinHosts(b, map[string][]netip.Addr{
		"vps.example.com":  {netip.MustParseAddr("203.0.113.7"), netip.MustParseAddr("203.0.113.8")},
		"exit.example.org": {netip.MustParseAddr("198.51.100.9")}, // not dialed directly: no effect on its outbound
	})
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	json.Unmarshal(p, &m)
	h := m["dns"].(map[string]any)["hosts"].(map[string]any)
	if l, _ := h["full:vps.example.com"].([]any); len(l) != 2 || l[0] != "203.0.113.7" {
		t.Fatalf("hosts: %v", h)
	}
	if len(m["dns"].(map[string]any)["servers"].([]any)) != 1 {
		t.Error("the DoH servers were lost")
	}
	strategies := 0
	for _, x := range m["outbounds"].([]any) {
		o := x.(map[string]any)
		ss, _ := o["streamSettings"].(map[string]any)
		so, _ := ss["sockopt"].(map[string]any)
		if so["domainStrategy"] != nil {
			strategies++
			if so["domainStrategy"] != "UseIPv4" || so["dialerProxy"] != nil || so["mark"] != float64(0x534d58) {
				t.Errorf("pinned outbound %v: %v", o["tag"], so)
			}
		}
	}
	if strategies != 1 {
		t.Errorf("%d outbounds resolve through the pins, want only the first hop", strategies)
	}

	// Mixed IP versions for one name are refused; nothing to pin leaves the config as it is.
	if _, err := PinHosts(b, map[string][]netip.Addr{"vps.example.com": {netip.MustParseAddr("203.0.113.7"), netip.MustParseAddr("2001:db8::7")}}); err == nil {
		t.Error("mixed IP versions accepted")
	}
	if same, _ := PinHosts(b, nil); string(same) != string(b) {
		t.Error("an empty pin changed the config")
	}

	// A first server given as an IP address has no name to pin.
	ip := strings.Replace(vpsLink, "vps.example.com", "203.0.113.5", 1)
	b, _ = Build(Spec{Hops: []Hop{OwnHop(own(t, ip))}, Inbound: goodIn, VPN: &VPN{DoH: []string{"https://1.1.1.1/dns-query"}, System: sys}})
	if hosts, _ := DirectServerHosts(b); len(hosts) != 0 {
		t.Errorf("IP server listed: %v", hosts)
	}

	// Group members are each dialed directly.
	g, err := Build(Spec{Hops: []Hop{GroupHop([]links.Outbound{own(t, vpsLink), own(t, second)}, StrategyFastest)}, Inbound: goodIn,
		Probe: Probe{URL: probeURL}, VPN: &VPN{DoH: []string{"https://1.1.1.1/dns-query"}, System: sys}})
	if err != nil {
		t.Fatal(err)
	}
	if hosts, _ := DirectServerHosts(g); len(hosts) != 2 {
		t.Errorf("group members: %v", hosts)
	}
}
