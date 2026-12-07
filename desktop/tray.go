package main

import (
	_ "embed"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/nuc134r/sockmnezia/core/engine"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var (
	//go:embed icons/tray-stopped.png
	iconStopped []byte
	//go:embed icons/tray-running.png
	iconRunning []byte // running, apps set up by hand (teal)
	//go:embed icons/tray-sysproxy.png
	iconSysProxy []byte // running as the system proxy (blue)
	//go:embed icons/tray-tun.png
	iconTUN []byte // running in TUN mode (purple)
	//go:embed icons/tray-error.png
	iconError []byte
)

// tray is the system tray icon and menu (docs/10 §4.3): state, start/stop, switch chain/server (recent
// first), system proxy mode, copy the SOCKS address, open, quit. The menu is rebuilt when what it shows
// changes.
type tray struct {
	d   *desk
	t   *application.SystemTray
	mu  sync.Mutex
	sig string
}

const trayRecent = 8

// setIcon sets the same icon for light and dark taskbars, so Windows never keeps showing a stale one in the
// other slot.
func (tr *tray) setIcon(b []byte) {
	tr.t.SetIcon(b)
	tr.t.SetDarkModeIcon(b)
}

func newTray(d *desk) *tray {
	tr := &tray{d: d, t: d.app.SystemTray.New()}
	tr.setIcon(iconStopped)
	if runtime.GOOS == "linux" {
		tr.t.SetLabel("sockmnezia") // the tray item's title (the tooltip's header); Wails says "Wails" otherwise
	}
	tr.t.SetTooltip("sockmnezia")
	tr.t.OnClick(d.show)
	tr.Refresh(d.e.Status())
	return tr
}

func (tr *tray) Refresh(st engine.Status) {
	servers, chains, groups := tr.d.e.ServerViews(), tr.d.e.Chains(), tr.d.e.Groups()
	recent := tr.d.prefs.Get().Recent
	name := currentName(st, servers)
	if st.Running {
		// A group's server in use, as in the Android notification: "Group (server)".
		for _, h := range st.Hops {
			if h.InUse != "" {
				name += " (" + h.InUse + ")"
			}
		}
	}
	failed := !st.Running && st.LastError != nil
	sig := fmt.Sprint(st.Running, failed, st.ChainID, st.ServerID, st.GroupID, st.SystemProxy, st.Mode, name, len(servers), len(chains), recent, tr.d.lang)
	for _, c := range chains {
		sig += c.ID + c.Name
	}
	for _, s := range servers {
		sig += s.ID + s.Name
	}
	for _, g := range groups {
		sig += g.ID + g.Name
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if sig == tr.sig {
		return
	}
	tr.sig = sig

	T := tr.d.tr
	switch {
	case st.Running && (st.VPN || st.Mode == engine.ModeVPN):
		tr.setIcon(iconTUN)
		tr.t.SetTooltip("sockmnezia · " + name + " · " + T("d_mode_tun"))
	case st.Running && st.SystemProxy != "":
		tr.setIcon(iconSysProxy)
		tr.t.SetTooltip("sockmnezia · " + name + " · " + T("d_mode_system"))
	case st.Running:
		tr.setIcon(iconRunning)
		tr.t.SetTooltip("sockmnezia · " + name)
	case failed:
		tr.setIcon(iconError)
		tr.t.SetTooltip("sockmnezia · " + T("conn_stopped"))
	default:
		tr.setIcon(iconStopped)
		tr.t.SetTooltip("sockmnezia · " + T("conn_stopped"))
	}

	m := tr.d.app.NewMenu()
	head := T("conn_stopped")
	if st.Running {
		head = T("d_running") + " · " + name
	}
	m.Add(head).SetEnabled(false)
	m.AddSeparator()
	if st.Running {
		m.Add(T("action_stop")).OnClick(func(*application.Context) { tr.d.stop() })
	} else {
		m.Add(T("action_start")).OnClick(func(*application.Context) { go tr.d.start() })
	}

	sub := m.AddSubmenu(T("selector_title"))
	type item struct{ key, label string }
	var cs, ss []item
	for _, c := range chains {
		if c.Error == nil {
			cs = append(cs, item{"c:" + c.ID, c.Name})
		}
	}
	for _, g := range groups { // groups (D46) are listed with the servers
		ss = append(ss, item{"g:" + g.ID, g.Name})
	}
	for _, s := range servers {
		ss = append(ss, item{"s:" + s.ID, s.Name})
	}
	order := func(l []item) []item { // recent first, then by name; at most trayRecent
		slices.SortStableFunc(l, func(a, b item) int {
			ia, ib := slices.Index(recent, a.key), slices.Index(recent, b.key)
			if ia < 0 {
				ia = 1 << 20
			}
			if ib < 0 {
				ib = 1 << 20
			}
			if ia != ib {
				return ia - ib
			}
			return strings.Compare(strings.ToLower(a.label), strings.ToLower(b.label))
		})
		return l[:min(len(l), trayRecent)]
	}
	active := "c:" + st.ChainID
	if st.ServerID != "" {
		active = "s:" + st.ServerID
	}
	if st.GroupID != "" {
		active = "g:" + st.GroupID
	}
	add := func(title string, l []item) {
		if len(l) == 0 {
			return
		}
		sub.Add(title).SetEnabled(false)
		for _, it := range order(l) {
			key := it.key
			sub.AddRadio(it.label, key == active).OnClick(func(*application.Context) { tr.d.selectKey(key) })
		}
	}
	add(T("selector_chains"), cs)
	if len(cs) > 0 && len(ss) > 0 {
		sub.AddSeparator()
	}
	add(T("selector_servers"), ss)
	if len(cs) > trayRecent || len(ss) > trayRecent {
		sub.AddSeparator()
		sub.Add(T("d_more")).OnClick(func(*application.Context) { tr.d.show(); tr.d.app.Event.Emit(EventNavigate, "servers") })
	}

	mode := m.AddSubmenu(T("d_mode"))
	cur := st.SystemProxy
	if st.Mode == engine.ModeVPN {
		cur = "tun"
	}
	for _, o := range []struct{ v, label string }{{"", "d_mode_off"}, {engine.SystemProxyOn, "d_mode_system"}, {"tun", "d_mode_tun"}} {
		v := o.v
		mode.AddRadio(T(o.label), cur == v).OnClick(func(*application.Context) { go tr.d.setSystemProxy(v) })
	}
	m.Add(T("d_copy_socks")).OnClick(func(*application.Context) { tr.d.copySocks() })
	m.AddSeparator()
	m.Add(T("d_open")).OnClick(func(*application.Context) { tr.d.show() })
	m.Add(T("d_quit")).OnClick(func(*application.Context) { tr.d.quit() })
	tr.t.SetMenu(m)
}

// currentName is the active chain's or single server's name.
func currentName(st engine.Status, servers []engine.ServerView) string {
	if st.ServerID != "" {
		for _, s := range servers {
			if s.ID == st.ServerID {
				return s.Name
			}
		}
	}
	return st.ChainName
}
