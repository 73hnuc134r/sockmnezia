package engine

import (
	"context"
	"testing"
	"time"
)

// The exit address equal to the first hop's address is reported; another one is not (D45).
func TestExitIsEntry(t *testing.T) {
	e, _ := Open(t.TempDir(), nil, "linux")
	id, _ := e.AddOwnServer("trojan://p@192.0.2.10:443#vps", "")
	e.SetActiveServer(id)
	ctx := context.Background()
	if !e.ExitIsEntry(ctx, "192.0.2.10") {
		t.Error("exit = entry not reported")
	}
	if e.ExitIsEntry(ctx, "198.51.100.7") || e.ExitIsEntry(ctx, "not-an-ip") {
		t.Error("false alarm")
	}
}

// Tests of the same entry host take turns; a waiting test gives up with its context.
func TestHostTurn(t *testing.T) {
	e, _ := Open(t.TempDir(), nil, "linux")
	id, _ := e.AddOwnServer("trojan://p@192.0.2.11:443#vps", "")
	c := &Chain{Hops: []ChainHop{{Kind: HopServer, Server: id}}}
	release, err := e.hostTurn(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 900*time.Millisecond)
	defer cancel()
	if _, err := e.hostTurn(ctx, c); err == nil {
		t.Fatal("second test of the same host did not wait")
	}
	release()
	r2, err := e.hostTurn(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	r2()
}
