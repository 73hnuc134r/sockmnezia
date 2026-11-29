package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Session log (D44): one record per run of the proxy, with when it started and ended, what it ran through
// (names as they were then) and the traffic. Kept on the device only, like the statistics. Updated only when
// the statistics are sampled (start, stop, restart, status reads; written at most once a minute while
// running), so it adds no timers or wake-ups of its own. A run that ends without Stop (the app or the phone
// killed) is closed at its last checkpoint and marked approximate the next time the log is loaded.

const (
	sessionsFile     = "sessions.json"
	sessionsKeepDays = 90
	sessionsKeepMax  = 1000
)

// Session ends.
const (
	SessionStopped     = "stopped"     // Stop
	SessionSwitched    = "switched"    // another chain/server or mode while running
	SessionInterrupted = "interrupted" // ended without Stop; End is the last checkpoint
)

// Session is one run of the proxy through one chain or server.
type Session struct {
	Start    time.Time `json:"start"`
	End      time.Time `json:"end,omitempty"`   // zero while it runs
	LastSeen time.Time `json:"last_seen"`       // the last checkpoint
	Ended    string    `json:"ended,omitempty"` // SessionStopped, SessionSwitched or SessionInterrupted
	Key      string    `json:"key"`             // "chain:<id>" or "server:<id>"
	Name     string    `json:"name"`            // the chain's or server's name then
	Hops     []string  `json:"hops,omitempty"`  // the hops' names then
	Mode     string    `json:"mode"`            // ModeProxy or ModeVPN
	Up       int64     `json:"up"`
	Down     int64     `json:"down"`
	Direct   int64     `json:"direct,omitempty"` // of which sent around the proxy by the rules (both ways)
	Running  bool      `json:"running,omitempty"`
}

type sessionStore struct {
	Sessions []*Session `json:"sessions"` // oldest first; the last may be open (End zero)
}

// loadSessionsLocked reads the log once; an open session left by an earlier process is closed at its last
// checkpoint as interrupted (this process has not opened one yet when the log is first read).
func (e *Engine) loadSessionsLocked() {
	if e.sessions != nil {
		return
	}
	e.sessions = &sessionStore{}
	if b, err := os.ReadFile(filepath.Join(e.dir, sessionsFile)); err == nil {
		json.Unmarshal(b, e.sessions)
	}
	changed := false
	for _, s := range e.sessions.Sessions {
		if s.End.IsZero() {
			s.End, s.Ended, s.Running = s.LastSeen, SessionInterrupted, false
			if s.End.IsZero() {
				s.End = s.Start
			}
			changed = true
		}
	}
	if changed {
		e.saveSessionsLocked()
	}
}

func (e *Engine) saveSessionsLocked() {
	cutoff := time.Now().AddDate(0, 0, -sessionsKeepDays)
	keep := e.sessions.Sessions[:0]
	for _, s := range e.sessions.Sessions {
		if s.End.IsZero() || s.End.After(cutoff) {
			keep = append(keep, s)
		}
	}
	if len(keep) > sessionsKeepMax {
		keep = keep[len(keep)-sessionsKeepMax:]
	}
	e.sessions.Sessions = keep
	b, _ := json.Marshal(e.sessions)
	tmp := filepath.Join(e.dir, sessionsFile+".tmp")
	if os.WriteFile(tmp, b, 0o600) == nil {
		os.Rename(tmp, filepath.Join(e.dir, sessionsFile))
	}
}

// sessionWhatLocked describes what the proxy runs through now: key, name, hop names and mode.
func (e *Engine) sessionWhatLocked() (key, name string, hops []string, mode string) {
	key, name = e.statsKeyLocked()
	if c := e.activeChainLocked(); c != nil {
		for _, h := range c.Hops {
			switch h.Kind {
			case HopAmnezia:
				n := "Amnezia"
				if l := e.st.Amnezia.Last; l != nil && l.Country != "" {
					n += " (" + l.Country + ")"
				}
				hops = append(hops, n)
			default:
				if s := e.serverLocked(h.Server); s != nil {
					hops = append(hops, s.Name)
				} else {
					hops = append(hops, "?")
				}
			}
		}
	}
	mode = ModeProxy
	if e.vpnFD >= 0 || e.tun != nil {
		mode = ModeVPN
	}
	return
}

// sessionStartLocked is called when an instance starts. A restart through the same chain/server in the same
// mode (a settings change) continues the open session; anything else closes it and opens a new one.
func (e *Engine) sessionStartLocked() {
	e.loadSessionsLocked()
	key, name, hops, mode := e.sessionWhatLocked()
	now := time.Now()
	if cur := e.sess; cur != nil {
		if cur.Key == key && cur.Mode == mode {
			cur.Name, cur.Hops, cur.LastSeen = name, hops, now
			e.saveSessionsLocked()
			return
		}
		e.sessionEndLocked(SessionSwitched)
	}
	s := &Session{Start: now, LastSeen: now, Key: key, Name: name, Hops: hops, Mode: mode}
	e.sessions.Sessions = append(e.sessions.Sessions, s)
	e.sess = s
	e.saveSessionsLocked()
}

// sessionAddLocked adds traffic sampled from the running instance to the open session.
func (e *Engine) sessionAddLocked(up, down, direct int64) {
	if e.sess == nil {
		return
	}
	e.sess.Up += max(up, 0)
	e.sess.Down += max(down, 0)
	e.sess.Direct += max(direct, 0)
}

// sessionCheckpointLocked records that the open session is still running (written with the statistics).
func (e *Engine) sessionCheckpointLocked() {
	if e.sess == nil {
		return
	}
	e.sess.LastSeen = time.Now()
	e.saveSessionsLocked()
}

// sessionEndLocked closes the open session.
func (e *Engine) sessionEndLocked(how string) {
	if e.sess == nil {
		return
	}
	now := time.Now()
	e.sess.End, e.sess.LastSeen, e.sess.Ended = now, now, how
	e.sess = nil
	e.saveSessionsLocked()
}

// Sessions returns the log, newest first, at most limit entries (0: all). The running session is included
// with Running set and End zero.
func (e *Engine) Sessions(limit int) []Session {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.sampleStatsLocked(false)
	e.loadSessionsLocked()
	all := e.sessions.Sessions
	out := make([]Session, 0, len(all))
	for i := len(all) - 1; i >= 0; i-- {
		s := *all[i]
		s.Hops = append([]string(nil), s.Hops...)
		s.Running = all[i] == e.sess
		out = append(out, s)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

// ClearSessions deletes the log; a running session stays, from now on.
func (e *Engine) ClearSessions() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.loadSessionsLocked()
	e.sessions.Sessions = nil
	if e.sess != nil {
		now := time.Now()
		e.sess.Start, e.sess.LastSeen, e.sess.Up, e.sess.Down, e.sess.Direct = now, now, 0, 0, 0
		e.sessions.Sessions = []*Session{e.sess}
	}
	e.saveSessionsLocked()
	return nil
}
