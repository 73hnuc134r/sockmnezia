package engine

import (
	"context"
	"errors"
	"net"
	"os"
	"sync/atomic"
	"testing"

	"github.com/nuc134r/sockmnezia/core/internal/geotest"
)

// Host names get the country of their address (D51), resolved once and cached; IP literals need no lookup.
func TestHostCountries(t *testing.T) {
	e, _ := Open(t.TempDir(), nil, "android")
	os.MkdirAll(e.GeoDir(), 0o700)
	if err := geotest.Write(e.GeoDir()); err != nil {
		t.Fatal(err)
	}
	var lookups atomic.Int32
	old := lookupHostIPs
	lookupHostIPs = func(_ context.Context, host string) ([]net.IP, error) {
		lookups.Add(1)
		if host == "ru.example.com" {
			return []net.IP{net.ParseIP("2001:db8::1"), net.ParseIP("198.51.100.7")}, nil
		}
		return nil, errors.New("no such host")
	}
	resolveReserved = true
	t.Cleanup(func() { lookupHostIPs, resolveReserved = old, false })

	e.AddOwnServer("trojan://p@ru.example.com:443#a", "")
	e.AddOwnServer("trojan://p@ru.example.com:8443#b", "")
	e.AddOwnServer("trojan://p@198.51.100.9:443#c", "")
	e.AddOwnServer("trojan://p@none.example.com:443#d", "")
	views := e.ServerViews()
	want := map[string]string{"a": "RU", "b": "RU", "c": "RU", "d": ""}
	for _, v := range views {
		if v.HostCountry != want[v.Name] {
			t.Errorf("%s: %q, want %q", v.Name, v.HostCountry, want[v.Name])
		}
	}
	if n := lookups.Load(); n != 2 { // one per name, none for the IP literal
		t.Fatalf("lookups: %d", n)
	}
	e.ServerViews()
	if n := lookups.Load(); n != 2 { // cached (the failure too, for an hour)
		t.Fatalf("lookups after cache: %d", n)
	}
	if got := e.cachedHostCountry("ru.example.com"); got != "RU" {
		t.Fatalf("cached: %q", got)
	}
}
