package engine

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/nuc134r/sockmnezia/core/runner"
)

// fakePaths is a running instance with given group probe results.
type fakePaths []runner.PathStatus

func (fakePaths) Close() error                                   { return nil }
func (fakePaths) Traffic() (int64, int64)                        { return 0, 0 }
func (fakePaths) HTTPClient(time.Duration) *http.Client          { return nil }
func (fakePaths) ExitIP(context.Context, string) (string, error) { return "", nil }
func (f fakePaths) Paths() []runner.PathStatus                   { return f }

// stopFake drops the fake instance, so the engine counts as stopped.
func stopFake(e *Engine) {
	e.mu.Lock()
	e.inst = nil
	e.mu.Unlock()
}

// The group hop in Status shows the live members and, for "Fastest", the member in use (D50).
func TestGroupHopRunningState(t *testing.T) {
	e, _ := Open(t.TempDir(), nil, "android")
	a, _ := e.AddOwnServer("trojan://p@a.example.com:443#a", "")
	b, _ := e.AddOwnServer("trojan://p@b.example.com:443#b", "")
	c, _ := e.AddOwnServer("trojan://p@c.example.com:443#c", "")
	x, _ := e.AddOwnServer("trojan://p@x.example.com:443#x", "")
	gid, err := e.SaveGroup(Group{Members: []string{a, b, c}})
	if err != nil {
		t.Fatal(err)
	}
	cid, err := e.SaveChain(Chain{Hops: []ChainHop{{Kind: HopServer, Server: x}, {Kind: HopGroup, Group: gid}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetActiveChain(cid); err != nil {
		t.Fatal(err)
	}
	if h := e.Status().Hops[1]; h.Running || h.InUse != "" {
		t.Fatalf("stopped: %+v", h)
	}
	e.mu.Lock()
	e.inst = fakePaths{{Tag: "exit-01", Alive: false}, {Tag: "exit-02", Alive: true, Ms: 300}, {Tag: "exit-03", Alive: true, Ms: 120}}
	e.mu.Unlock()
	st := e.Status()
	if h := st.Hops[1]; !h.Running || h.Live != 2 || h.InUse != "c" || h.InUseMs != 120 {
		t.Fatalf("running: %+v", h)
	}
	if st.Hops[0].Running || st.Hops[0].InUse != "" {
		t.Fatalf("plain hop: %+v", st.Hops[0])
	}

	// "Any live one" has no single member in use. Saved while stopped: saving a running group restarts the proxy, and
	// starting real Xray while another instance's probes dial races on Xray's global dialer.
	stopFake(e)
	if _, err := e.SaveGroup(Group{ID: gid, Members: []string{a, b, c}, Strategy: GroupAnyLive}); err != nil {
		t.Fatal(err)
	}
	e.mu.Lock()
	e.inst = fakePaths{{Tag: "exit-01", Alive: false}, {Tag: "exit-02", Alive: true, Ms: 300}, {Tag: "exit-03", Alive: true, Ms: 120}}
	e.mu.Unlock()
	if h := e.Status().Hops[1]; h.InUse != "" || h.Live != 2 {
		t.Fatalf("any live: %+v", h)
	}

	// "Priority": the first live member in order, not the fastest (D51); the config uses roundRobin.
	stopFake(e)
	if _, err := e.SaveGroup(Group{ID: gid, Members: []string{a, b, c}, Strategy: GroupPriority}); err != nil {
		t.Fatal(err)
	}
	e.mu.Lock()
	e.inst = fakePaths{{Tag: "exit-01", Alive: false}, {Tag: "exit-02", Alive: true, Ms: 300}, {Tag: "exit-03", Alive: true, Ms: 120}}
	cfg, err := e.buildLocked()
	e.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cfg), `"roundRobin"`) {
		t.Fatalf("priority config: %s", cfg)
	}
	if h := e.Status().Hops[1]; h.InUse != "b" || h.InUseMs != 300 || h.Strategy != GroupPriority {
		t.Fatalf("priority: %+v", h)
	}
	if g := e.Groups()[0]; g.Strategy != GroupPriority {
		t.Fatalf("saved strategy: %v", g.Strategy)
	}
	e.mu.Lock()
	e.inst = nil
	e.mu.Unlock()
}
