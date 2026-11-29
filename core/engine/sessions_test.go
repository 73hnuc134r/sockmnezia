package engine

import (
	"context"
	"testing"

	"github.com/nuc134r/sockmnezia/core/xrayconf"
)

// A run is one session with its names and traffic; a restart through the same server continues it, switching
// to another server opens a new one; an open session left by a killed process is closed as interrupted.
func TestSessions(t *testing.T) {
	dir := t.TempDir()
	e, _ := Open(dir, nil, "linux")
	a, _ := e.AddOwnServer("trojan://p@a.example.com:443#vps-a", "")
	b, _ := e.AddOwnServer("trojan://p@b.example.com:443#vps-b", "")
	e.SetActiveServer(a)
	inst := &countingInst{}
	launch := func([]byte, string) (Instance, error) { return inst, nil }
	sys := xrayconf.SystemTUN{Gateway: []string{"172.19.0.1/30"}, Routes: []string{"0.0.0.0/0"}}
	if err := e.StartTUN(context.Background(), sys, launch); err != nil {
		t.Fatal(err)
	}
	inst.up, inst.down, inst.dUp = 1000, 5000, 100
	e.Status()
	e.mu.Lock()
	e.restartLocked() // e.g. a settings change: same server, same mode
	e.mu.Unlock()
	inst.up, inst.down, inst.dUp = 200, 300, 0 // the new instance's counters
	e.Status()

	if s := e.Sessions(0); len(s) != 1 || !s[0].Running || s[0].Up != 1200 || s[0].Down != 5300 || s[0].Direct != 100 ||
		s[0].Name != "vps-a" || len(s[0].Hops) != 1 || s[0].Hops[0] != "vps-a" || s[0].Mode != ModeVPN {
		t.Fatalf("after restart: %+v", s)
	}

	e.SetActiveServer(b) // restarts through another server
	if s := e.Sessions(0); len(s) != 2 || !s[0].Running || s[0].Name != "vps-b" || s[1].Ended != SessionSwitched || s[1].End.IsZero() {
		t.Fatalf("after switch: %+v", s)
	}

	// The process dies without Stop: the next load closes the open session at its last checkpoint.
	e2, _ := Open(dir, nil, "linux")
	s := e2.Sessions(0)
	if len(s) != 2 || s[0].Running || s[0].Ended != SessionInterrupted || s[0].End.IsZero() {
		t.Fatalf("after a kill: %+v", s)
	}

	e.Stop()
	if err := e2.ClearSessions(); err != nil || len(e2.Sessions(0)) != 0 {
		t.Fatal("not cleared", err)
	}
}
