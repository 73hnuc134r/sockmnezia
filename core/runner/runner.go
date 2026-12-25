// Package runner runs a generated config in embedded Xray-core and offers in-process dialing through it.
package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/xtls/xray-core/app/observatory"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/features/extension"
	"github.com/xtls/xray-core/features/routing"
	"github.com/xtls/xray-core/features/stats"
	"github.com/xtls/xray-core/infra/conf/serial"

	xnet "github.com/xtls/xray-core/common/net"
)

// Instance is a running Xray.
type Instance struct {
	inst   *core.Instance
	closed atomic.Bool
	stop   chan struct{} // closed by Close: ends the priority loop
}

// Start loads cfg (JSON) and starts it. Listening errors (port in use) are returned here.
func Start(cfg []byte) (*Instance, error) {
	pb, err := serial.LoadJSONConfig(bytes.NewReader(cfg))
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	inst, err := core.New(pb)
	if err != nil {
		reinstall()
		return nil, fmt.Errorf("config: %w", err)
	}
	i := &Instance{inst: inst, stop: make(chan struct{})}
	register(i) // before Start: core.New replaced the dialer globals
	if err := inst.Start(); err != nil {
		unregister(i)
		inst.Close()
		return nil, err
	}
	attachLog()
	if bals := priorityBalancers(cfg); len(bals) > 0 {
		go i.pinPriority(bals, time.Second)
	}
	return i, nil
}

// priorityBalancers returns the tags of cfg's balancers using xrayconf.StrategyPriority (roundRobin), with their
// selector prefixes.
func priorityBalancers(cfg []byte) map[string][]string {
	var c struct {
		Routing struct {
			Balancers []struct {
				Tag      string   `json:"tag"`
				Selector []string `json:"selector"`
				Strategy struct {
					Type string `json:"type"`
				} `json:"strategy"`
			} `json:"balancers"`
		} `json:"routing"`
	}
	if json.Unmarshal(cfg, &c) != nil {
		return nil
	}
	out := map[string][]string{}
	for _, b := range c.Routing.Balancers {
		if b.Strategy.Type == "roundRobin" {
			out[b.Tag] = b.Selector
		}
	}
	return out
}

// pinPriority keeps each priority balancer on the first live path in tag order (exit-01 first: the group's
// order), checking the probe results every interval; with no live path it clears the override, and the
// balancer falls back to block (D51).
func (i *Instance) pinPriority(bals map[string][]string, interval time.Duration) {
	r, ok := i.inst.GetFeature(routing.RouterType()).(routing.BalancerOverrider)
	if !ok {
		return
	}
	pinned := map[string]string{}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		paths := i.Paths()
		sort.Slice(paths, func(a, b int) bool { return paths[a].Tag < paths[b].Tag })
		for tag, sel := range bals {
			want := ""
			for _, p := range paths {
				if p.Alive && hasPrefix(p.Tag, sel) {
					want = p.Tag
					break
				}
			}
			if pinned[tag] != want {
				if r.SetOverrideTarget(tag, want) == nil {
					pinned[tag] = want
				}
			}
		}
		select {
		case <-i.stop:
			return
		case <-t.C:
		}
	}
}

func hasPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// Pinned returns the path a priority balancer is pinned to ("" when none or no such balancer).
func (i *Instance) Pinned(balancer string) string {
	r, ok := i.inst.GetFeature(routing.RouterType()).(routing.BalancerOverrider)
	if !ok {
		return ""
	}
	t, _ := r.GetOverrideTarget(balancer)
	return t
}

// Check loads cfg without starting anything (config validation by Xray itself).
func Check(cfg []byte) error {
	pb, err := serial.LoadJSONConfig(bytes.NewReader(cfg))
	if err != nil {
		return err
	}
	inst, err := core.New(pb)
	reinstall() // core.New replaced the dialer globals
	if err != nil {
		return err
	}
	return inst.Close()
}

// GroupLive reports whether the config's group probes found a live path yet; true when the config has no group
// (no observatory).
func (i *Instance) GroupLive() bool {
	o, ok := i.inst.GetFeature(extension.ObservatoryType()).(extension.Observatory)
	if !ok || o == nil {
		return true
	}
	r, err := o.GetObservation(context.Background())
	if err != nil {
		return false
	}
	res, ok := r.(*observatory.ObservationResult)
	if !ok {
		return true
	}
	for _, st := range res.GetStatus() {
		if st.GetAlive() {
			return true
		}
	}
	return false
}

// PathStatus is the last probe result of one group path (its exit outbound tag, e.g. "exit-01").
type PathStatus struct {
	Tag   string
	Alive bool
	Ms    int64 // average delay of the recent successful probes
}

// Paths returns the group probe results, nil when the config has no group or nothing was probed yet.
func (i *Instance) Paths() []PathStatus {
	o, ok := i.inst.GetFeature(extension.ObservatoryType()).(extension.Observatory)
	if !ok || o == nil {
		return nil
	}
	r, err := o.GetObservation(context.Background())
	if err != nil {
		return nil
	}
	res, ok := r.(*observatory.ObservationResult)
	if !ok {
		return nil
	}
	var out []PathStatus
	for _, st := range res.GetStatus() {
		out = append(out, PathStatus{Tag: st.GetOutboundTag(), Alive: st.GetAlive(), Ms: st.GetDelay()})
	}
	return out
}

// Close stops the instance and frees its ports.
func (i *Instance) Close() error {
	if i.closed.Swap(true) {
		return nil
	}
	close(i.stop)
	unregister(i)
	return i.inst.Close()
}

// Dial opens a TCP connection to addr through the instance's routing (as if it came from the local proxy,
// including the locked block rules), without a listening port.
func (i *Instance) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	if network != "tcp" && network != "tcp4" && network != "tcp6" {
		return nil, errors.New("only tcp")
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	p, err := strconv.Atoi(port)
	if err != nil {
		return nil, err
	}
	dest := xnet.TCPDestination(xnet.ParseAddress(host), xnet.Port(p))
	return core.Dial(ctx, i.inst, dest)
}

// HTTPClient returns a client whose connections go through the instance.
func (i *Instance) HTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:             nil,
			DialContext:       i.Dial,
			DisableKeepAlives: true,
		},
	}
}

// Traffic returns bytes sent and received through the local proxy inbounds since start.
func (i *Instance) Traffic() (up, down int64) {
	m, _ := i.inst.GetFeature(stats.ManagerType()).(stats.Manager)
	if m == nil {
		return 0, 0
	}
	// xrayconf.TagSocksIn, TagHTTPIn, TagTunIn, TagSysProxyIn (the desktop's system-proxy port)
	for _, tag := range []string{"socks-in", "http-in", "tun-in", "sysproxy-in"} {
		if c := m.GetCounter("inbound>>>" + tag + ">>>traffic>>>uplink"); c != nil {
			up += c.Value()
		}
		if c := m.GetCounter("inbound>>>" + tag + ">>>traffic>>>downlink"); c != nil {
			down += c.Value()
		}
	}
	return
}

// DirectTraffic returns bytes sent and received directly (the direct outbound: rules sending traffic around
// the proxy) since start.
func (i *Instance) DirectTraffic() (up, down int64) {
	m, _ := i.inst.GetFeature(stats.ManagerType()).(stats.Manager)
	if m == nil {
		return 0, 0
	}
	if c := m.GetCounter("outbound>>>direct>>>traffic>>>uplink"); c != nil { // xrayconf.TagDirect
		up = c.Value()
	}
	if c := m.GetCounter("outbound>>>direct>>>traffic>>>downlink"); c != nil {
		down = c.Value()
	}
	return
}

// ExitIP asks url (a "what is my IP" endpoint returning the address as text) through the instance.
func (i *Instance) ExitIP(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := i.HTTPClient(15 * time.Second).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 256))
	if err != nil {
		return "", err
	}
	ip := string(bytes.TrimSpace(b))
	if net.ParseIP(ip) == nil {
		return "", fmt.Errorf("unexpected answer from %s", url)
	}
	return ip, nil
}
