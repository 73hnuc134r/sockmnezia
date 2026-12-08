package tun

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/nuc134r/sockmnezia/core/geo"
	"github.com/nuc134r/sockmnezia/core/runner"
	"github.com/nuc134r/sockmnezia/core/xrayconf"
)

// running is what the service runs; runner.Instance in the real service, a fake in tests.
type running interface {
	Close() error
	Traffic() (up, down int64)
}

// saved is the service's state file: the last config and whether it runs or blocks.
type saved struct {
	Config string `json:"config"`
	GeoDir string `json:"geo"`
	Active bool   `json:"active"`
	// Pins are the last addresses found for the names of the servers Xray dials directly (D55): used when a
	// lookup fails, e.g. at boot before the network is up.
	Pins map[string][]netip.Addr `json:"pins,omitempty"`
}

// Service is the system service side.
type Service struct {
	Version  string
	StateDir string // administrators/root only
	// start runs a config; runner.Start by default.
	start func(cfg []byte) (running, error)
	// resolve looks up server names outside the tun (Linux, D55): called with no tun up, it returns what it
	// found (names it couldn't resolve are left out). Nil: names are not pinned (Windows resolves them itself).
	resolve func(hosts []string) map[string][]netip.Addr

	mu    sync.Mutex
	inst  running
	state saved
	geo   string // geoStamp of the geo files the running instance loaded
}

// geoStamp identifies the geo files in dir (names, sizes, times): Xray reads them only when it starts, so
// new files (the app updated them) need a restart even when the config is the same (D56).
func geoStamp(dir string) string {
	if dir == "" {
		return ""
	}
	l, _ := os.ReadDir(dir)
	var b strings.Builder
	for _, f := range l {
		if fi, err := f.Info(); err == nil && strings.HasSuffix(f.Name(), ".dat") {
			fmt.Fprintf(&b, "%s:%d:%d;", f.Name(), fi.Size(), fi.ModTime().UnixNano())
		}
	}
	return b.String()
}

func (s *Service) run(cfg []byte, geoDir string) (running, error) {
	if s.start != nil {
		return s.start(cfg)
	}
	if geoDir != "" {
		geo.SetAssetDir(geoDir)
	}
	return runner.Start(cfg)
}

func (s *Service) statePath() string { return filepath.Join(s.StateDir, "tun.json") }

// Load resumes the last state (at boot, after a restart): the config, or the same config blocking everything.
func (s *Service) Load() error {
	b, err := os.ReadFile(s.statePath())
	if err != nil {
		return nil // nothing sent yet
	}
	var st saved
	if err := json.Unmarshal(b, &st); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = st
	if err := s.applyLocked(); err != nil {
		return err
	}
	return s.saveLocked() // fresh pins
}

// applyLocked runs the saved state: its config when active, otherwise the config with everything blocked.
func (s *Service) applyLocked() error {
	if s.inst != nil {
		s.inst.Close()
		s.inst = nil
	}
	cfg := []byte(s.state.Config)
	if !s.state.Active {
		var err error
		if cfg, err = xrayconf.BlockAll(cfg); err != nil {
			return err
		}
	}
	if err := checkConfig(cfg); err != nil {
		return err
	}
	if s.state.Active {
		var err error
		if cfg, err = s.pinLocked(cfg); err != nil {
			return err
		}
	}
	stamp := geoStamp(s.state.GeoDir)
	inst, err := s.run(cfg, s.state.GeoDir)
	if err != nil {
		return err
	}
	s.inst = inst
	s.geo = stamp
	return nil
}

// pinLocked resolves the names of the servers Xray dials directly while no tun is up (the old instance is
// closed) and pins the answers in cfg, falling back to the last answers; see xrayconf.PinHosts.
func (s *Service) pinLocked(cfg []byte) ([]byte, error) {
	if s.resolve == nil {
		return cfg, nil
	}
	hosts, err := xrayconf.DirectServerHosts(cfg)
	if err != nil || len(hosts) == 0 {
		return cfg, err
	}
	found := s.resolve(hosts)
	pins := map[string][]netip.Addr{}
	for _, h := range hosts {
		if a := found[h]; len(a) > 0 {
			pins[h] = a
		} else if a := s.state.Pins[h]; len(a) > 0 {
			pins[h] = a
		}
	}
	s.state.Pins = pins
	return xrayconf.PinHosts(cfg, pins)
}

func (s *Service) saveLocked() error {
	b, _ := json.Marshal(s.state)
	tmp := s.statePath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.statePath())
}

// checkConfig: only audited configs with the tun inbound.
func checkConfig(cfg []byte) error {
	if err := xrayconf.Audit(cfg); err != nil {
		return fmt.Errorf("config refused: %w", err)
	}
	if !xrayconf.HasTun(cfg) {
		return errors.New("config refused: no tun inbound")
	}
	return nil
}

// Serve answers the app until the listener closes; connections come and go, the TUN stays.
func (s *Service) Serve(l net.Listener) error {
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer c.Close()
			s.handle(newConn(c))
		}()
	}
}

func (s *Service) handle(c *conn) {
	for {
		var req request
		if err := c.read(&req); err != nil {
			return
		}
		var resp response
		switch req.Op {
		case "hello":
			resp.Version = s.Version
			s.mu.Lock()
			resp.Active = s.state.Active && s.inst != nil
			s.mu.Unlock()
		case "start":
			if err := s.startConfig([]byte(req.Config), req.GeoDir); err != nil {
				resp.Error = err.Error()
			}
		case "stop":
			if err := s.block(); err != nil {
				resp.Error = err.Error()
			}
		case "traffic":
			s.mu.Lock()
			if s.inst != nil && s.state.Active {
				resp.Up, resp.Down = s.inst.Traffic()
				if d, ok := s.inst.(interface{ DirectTraffic() (int64, int64) }); ok {
					resp.DUp, resp.DDown = d.DirectTraffic()
				}
			}
			s.mu.Unlock()
		default:
			resp.Error = "unknown request"
		}
		if c.write(resp) != nil {
			return
		}
	}
}

// startConfig runs cfg (unchanged when it already runs: the app attaching after a restart).
func (s *Service) startConfig(cfg []byte, geoDir string) error {
	if err := checkConfig(cfg); err != nil {
		return err
	}
	if geoDir != "" && !filepath.IsAbs(geoDir) {
		return errors.New("geo directory must be absolute")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Active && s.inst != nil && bytes.Equal([]byte(s.state.Config), cfg) && s.state.GeoDir == geoDir &&
		s.geo == geoStamp(geoDir) {
		return nil
	}
	prev := s.state
	s.state = saved{Config: string(cfg), GeoDir: geoDir, Active: true, Pins: prev.Pins}
	if err := s.applyLocked(); err != nil {
		s.state = prev
		s.applyLocked() // back to what ran (or blocked) before
		return err
	}
	return s.saveLocked()
}

// block keeps the tun with everything blocked (the user stopped the proxy in TUN mode).
func (s *Service) block() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Config == "" {
		return nil
	}
	s.state.Active = false
	if err := s.saveLocked(); err != nil {
		return err
	}
	return s.applyLocked()
}

// Close stops Xray (the service is stopping: uninstall or shutdown); the routes go with it.
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.inst != nil {
		s.inst.Close()
		s.inst = nil
	}
}
