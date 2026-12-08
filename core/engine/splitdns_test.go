package engine

import (
	"context"
	"strings"
	"testing"

	"github.com/nuc134r/sockmnezia/core/routing"
	"github.com/nuc134r/sockmnezia/core/xrayconf"
)

// D56: desktop TUN looks up the names of direct rules with the direct servers (defaults or the user's), the
// rest through the chain; answers are IPv4 unless IPv6 is on. The servers must be https:// IP addresses.
func TestTUNLookups(t *testing.T) {
	e, _ := Open(t.TempDir(), nil, "linux")
	id, _ := e.AddOwnServer("trojan://p@a.example.com:443#vps", "")
	e.SetActiveServer(id)
	s := e.GetSettings()
	s.Routing.Rules = []routing.Rule{{Domain: []string{"domain:example.ru"}, OutboundTag: routing.OutDirect}}
	if err := e.SetSettings(s); err != nil {
		t.Fatal(err)
	}
	var cfg string
	launch := func(c []byte, _ string) (Instance, error) { cfg = string(c); return &countingInst{}, nil }
	sys := xrayconf.SystemTUN{Gateway: []string{"172.19.0.1/30"}, Routes: []string{"0.0.0.0/1", "128.0.0.0/1"}}
	if err := e.StartTUN(context.Background(), sys, launch); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cfg, directDoHURLs[0]) || !strings.Contains(cfg, dohURLs[0]) || !strings.Contains(cfg, `"UseIPv4"`) {
		t.Fatalf("default lookups: %s", cfg)
	}

	s = e.GetSettings()
	s.Options.VPN.DirectDoH = []string{" https://192.0.2.53 ", ""}
	s.Options.VPN.DoH = []string{"https://198.51.100.53/q"}
	s.Options.VPN.IPv6 = true
	if err := e.SetSettings(s); err != nil {
		t.Fatal(err)
	}
	if got := e.GetSettings().Options.VPN.DirectDoH; len(got) != 1 || got[0] != "https://192.0.2.53/dns-query" {
		t.Errorf("normalized: %v", got)
	}
	if !strings.Contains(cfg, "https://192.0.2.53/dns-query") || !strings.Contains(cfg, "https://198.51.100.53/q") ||
		strings.Contains(cfg, dohURLs[0]) || !strings.Contains(cfg, `"UseIP"`) {
		t.Fatalf("custom lookups (restarted with the new settings): %s", cfg)
	}

	s = e.GetSettings()
	s.Options.VPN.DirectDNSOff = true
	e.SetSettings(s)
	if strings.Contains(cfg, xrayconf.RuleDNSDirect) {
		t.Error("split DNS still on")
	}

	for _, bad := range []string{"http://192.0.2.53/dns-query", "https://dns.example/dns-query", "192.0.2.53"} {
		s = e.GetSettings()
		s.Options.VPN.DirectDoH = []string{bad}
		if err := e.SetSettings(s); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	e.Stop()
}
