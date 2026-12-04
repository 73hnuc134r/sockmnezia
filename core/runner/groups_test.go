package runner_test

import (
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nuc134r/sockmnezia/core/links"
	"github.com/nuc134r/sockmnezia/core/xrayconf"
)

// A server group (D46) in real Xray: the probes find which member is alive and traffic goes through it; with
// every member down, nothing gets through (the balancer falls back to block, never direct).
//
// The probe is HTTPS to example.com, redirected by the fake upstreams to a local TLS server whose certificate
// (valid for example.com) is trusted through SSL_CERT_FILE. This file sorts before integration_test.go, so the
// system roots are first loaded here.
func TestGroupFailover(t *testing.T) {
	probe := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	t.Cleanup(probe.Close)
	certFile := filepath.Join(t.TempDir(), "ca.pem")
	os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: probe.Certificate().Raw}), 0o600)
	t.Setenv("SSL_CERT_FILE", certFile)
	probeAddr := strings.TrimPrefix(probe.URL, "https://")

	target := httpTarget(t, "hello-group")
	redirects := map[string]string{"target.test": fmt.Sprintf("127.0.0.1:%d", target), "example.com": probeAddr}
	portA, stopA := upstream(t, "ws", redirects)
	portB, stopB := upstream(t, "ws", redirects)
	stopA() // member A is down from the start

	group := xrayconf.GroupHop([]links.Outbound{ownLink(portA), ownLink(portB)}, "")
	c := startClient(t, xrayconf.Spec{
		Hops:  []xrayconf.Hop{group},
		Probe: xrayconf.Probe{URL: "https://example.com/", Interval: 30 * time.Second},
	})
	// The first probe round runs at start; until it finishes traffic is blocked.
	deadline := time.Now().Add(10 * time.Second)
	for {
		got, err := c.get("target.test", c.in.User, c.in.Pass)
		if err == nil && got == "hello-group" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("never went through the live member: %q %v", got, err)
		}
		time.Sleep(300 * time.Millisecond)
	}

	stopB()
	// Every member down: fail-closed.
	c.mustFail("target.test")
}
