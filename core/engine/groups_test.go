package engine

import (
	"encoding/json"
	"strings"
	"testing"
)

// Groups (D46): saved, selected on their own or used in a chain, built into a balancer; a server in a group
// and a group in a chain cannot be deleted; shared and imported back without duplicates.
func TestGroups(t *testing.T) {
	e, _ := Open(t.TempDir(), nil, "android")
	a, _ := e.AddOwnServer("trojan://p@a.example.com:443#a", "")
	b, _ := e.AddOwnServer("trojan://p@b.example.com:443#b", "")
	c, _ := e.AddOwnServer("trojan://p@c.example.com:443#c", "")

	if _, err := e.SaveGroup(Group{Members: []string{a}}); code(err) != CodeInvalidSettings {
		t.Fatal("one-member group saved", err)
	}
	if _, err := e.SaveGroup(Group{Members: []string{a, a}}); code(err) != CodeInvalidSettings {
		t.Fatal("duplicate member saved", err)
	}
	gid, err := e.SaveGroup(Group{Name: " pair ", Members: []string{a, b}})
	if err != nil {
		t.Fatal(err)
	}
	g := e.Groups()[0]
	if g.Name != "pair" || g.Strategy != GroupFastest || len(g.Members) != 2 || g.Members[1].Name != "b" {
		t.Fatalf("%+v", g)
	}

	// Selected on its own: the config balances over both, falls back to block, probes the exit-IP URL.
	if err := e.SetActiveGroup(gid); err != nil {
		t.Fatal(err)
	}
	st := e.Status()
	if st.GroupID != gid || st.ServerID != "" || st.ChainID != "" || len(st.Hops) != 1 || st.Hops[0].Kind != HopGroup || len(st.Hops[0].Members) != 2 {
		t.Fatalf("status: %+v", st)
	}
	e.mu.Lock()
	cfg, err := e.buildLocked()
	e.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	json.Unmarshal(cfg, &m)
	bal := m["routing"].(map[string]any)["balancers"].([]any)[0].(map[string]any)
	if bal["fallbackTag"] != "block" || bal["strategy"].(map[string]any)["type"] != "leastPing" {
		t.Fatalf("balancer: %v", bal)
	}
	pc := m["burstObservatory"].(map[string]any)["pingConfig"].(map[string]any)
	if pc["destination"] != e.Snapshot().Options.ExitIPURL || pc["interval"] != "1m0s" || pc["sampling"] != float64(3) || pc["timeout"] != "10s" {
		t.Fatalf("probes: %v", pc)
	}

	// In a chain; the group can't be deleted while used, nor its servers.
	cid, err := e.SaveChain(Chain{Hops: []ChainHop{{Kind: HopGroup, Group: gid}, {Kind: HopServer, Server: c}}})
	if err != nil {
		t.Fatal(err)
	}
	if ch := e.Chains()[len(e.Chains())-1]; ch.Name != "pair → c" || ch.Hops[0].Name != "pair" {
		t.Fatalf("chain: %+v", ch)
	}
	if err := e.DeleteGroup(gid); code(err) != CodeServerInUse {
		t.Fatal("group in a chain deleted", err)
	}
	if err := e.RemoveOwnServer(a); code(err) != CodeServerInUse || !strings.Contains(err.(*Error).Detail, "pair") {
		t.Fatal("server in a group deleted", err)
	}
	if err := e.SetActiveChain(cid); err != nil || e.Status().GroupID != "" {
		t.Fatal("chain selection kept the group", err)
	}

	// Share everything and import it into a fresh engine: same group, same chain.
	all, err := e.ShareAll()
	if err != nil || !strings.Contains(all, GroupHeader+"?") || !strings.Contains(all, GroupHopLine+"?") {
		t.Fatalf("%v\n%s", err, all)
	}
	e2, _ := Open(t.TempDir(), nil, "android")
	r, err := e2.Import(all, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Groups) != 1 || len(r.Chains) != 1 || len(e2.Groups()) != 1 || len(e2.Snapshot().Own) != 3 {
		t.Fatalf("import: %+v groups=%d", r, len(e2.Groups()))
	}
	last := e2.Chains()[len(e2.Chains())-1]
	if h := last.Hops[0]; h.Kind != HopGroup || h.Group != e2.Groups()[0].ID {
		t.Fatalf("imported chain: %+v", last)
	}
	// Again: nothing new.
	r, _ = e2.Import(all, true)
	if len(r.Groups) != 0 || len(r.KnownGroups) != 1 || len(r.NewServers) != 0 {
		t.Fatalf("re-import: %+v", r)
	}

	// Deleting the chain frees the group; deleting the selected group selects a chain or nothing.
	e.DeleteChain(cid)
	e.SetActiveGroup(gid)
	if err := e.DeleteGroup(gid); err != nil || len(e.Groups()) != 0 || e.Status().GroupID != "" {
		t.Fatal("group not deleted", err)
	}
}

// A full Xray config that balances between servers (an operator's setup) imports as a group of them.
func TestImportBalancedConfig(t *testing.T) {
	e, _ := Open(t.TempDir(), nil, "linux")
	cfg := `{
	  "remarks": "My VPN",
	  "outbounds": [
	    {"tag": "srv-1", "protocol": "trojan", "settings": {"servers": [{"address": "a.example.com", "port": 443, "password": "p"}]}},
	    {"tag": "srv-2", "protocol": "trojan", "settings": {"servers": [{"address": "b.example.com", "port": 443, "password": "p"}]}},
	    {"tag": "direct", "protocol": "freedom"}
	  ],
	  "routing": {"balancers": [{"tag": "bal", "selector": ["srv-"], "strategy": {"type": "leastPing"}, "fallbackTag": "direct"}]},
	  "burstObservatory": {"subjectSelector": ["srv-"]}
	}`
	r, err := e.Import(cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	gs := e.Groups()
	if len(r.NewServers) != 2 || len(gs) != 1 || gs[0].Name != "My VPN" || len(gs[0].Members) != 2 || gs[0].Strategy != GroupFastest {
		t.Fatalf("%+v %+v", r, gs)
	}
}
