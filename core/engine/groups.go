package engine

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nuc134r/sockmnezia/core/xrayconf"
)

// Server groups (D46): several own servers used as one hop. Xray probes the group's paths through the exit-IP
// check URL and sends traffic through a live one (Fastest by default); with none alive, traffic stops.

// HopGroup is a chain hop that is a saved group.
const HopGroup = "group"

// Group strategies as stored and shown.
const (
	GroupFastest  = "fastest"
	GroupAnyLive  = "any"
	GroupPriority = "priority" // the first live member in the group's order (D51)
)

// groupStrategy returns s if it is a known strategy, GroupFastest otherwise.
func groupStrategy(s string) string {
	if s == GroupAnyLive || s == GroupPriority {
		return s
	}
	return GroupFastest
}

// GroupRef is the prefix TestSaved and LastTest take in place of a chain ID to name a group ("group:<id>").
const GroupRef = "group:"

// Group is a saved group of own servers.
type Group struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Members  []string `json:"members"`  // OwnServer IDs, 2..xrayconf.MaxGroup
	Strategy string   `json:"strategy"` // GroupFastest (default), GroupAnyLive or GroupPriority
}

// GroupInfo is a group as the UI shows it.
type GroupInfo struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Strategy string      `json:"strategy"`
	Members  []HopInfo   `json:"members"`
	Active   bool        `json:"active"`            // selected on its own
	UsedIn   []string    `json:"used_in,omitempty"` // names of the chains using it
	Last     *TestResult `json:"last,omitempty"`
}

func (e *Engine) groupLocked(id string) *Group {
	for i := range e.st.Groups {
		if e.st.Groups[i].ID == id {
			return &e.st.Groups[i]
		}
	}
	return nil
}

func xrayStrategy(s string) string {
	switch s {
	case GroupAnyLive:
		return xrayconf.StrategyAnyLive
	case GroupPriority:
		return xrayconf.StrategyPriority
	}
	return xrayconf.StrategyFastest
}

// probeLocked is how the paths of a group are checked: the exit-IP check URL, every 3 minutes on a phone
// (battery), every minute elsewhere.
func (e *Engine) probeLocked() xrayconf.Probe {
	iv := time.Minute
	if e.OS == "android" {
		iv = 3 * time.Minute
	}
	return xrayconf.Probe{URL: e.st.Options.ExitIPURL, Interval: iv}
}

func (e *Engine) groupInfoLocked(g *Group) GroupInfo {
	gi := GroupInfo{ID: g.ID, Name: g.Name, Strategy: g.Strategy, Active: e.st.ActiveGroup == g.ID}
	for _, m := range g.Members {
		gi.Members = append(gi.Members, e.hopInfoLocked(ChainHop{Kind: HopServer, Server: m}))
	}
	for _, c := range e.st.Chains {
		for _, h := range c.Hops {
			if h.Kind == HopGroup && h.Group == g.ID {
				gi.UsedIn = append(gi.UsedIn, e.chainNameLocked(&c))
				break
			}
		}
	}
	if r, ok := e.st.Tests[testKey(GroupRef+g.ID, "")]; ok {
		gi.Last = &r
	}
	return gi
}

// Groups lists the saved groups.
func (e *Engine) Groups() []GroupInfo {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []GroupInfo{}
	for i := range e.st.Groups {
		out = append(out, e.groupInfoLocked(&e.st.Groups[i]))
	}
	return out
}

// SaveGroup adds (empty ID) or replaces a group after validating it and returns its ID. Saving a group the
// proxy runs through restarts it.
func (e *Engine) SaveGroup(g Group) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	g.Name = strings.TrimSpace(g.Name)
	g.Strategy = groupStrategy(g.Strategy)
	if len(g.Members) < 2 || len(g.Members) > xrayconf.MaxGroup {
		return "", &Error{Code: CodeInvalidSettings, Field: "members", Detail: fmt.Sprintf("a group has 2 to %d servers", xrayconf.MaxGroup)}
	}
	seen := map[string]bool{}
	for _, m := range g.Members {
		if e.serverLocked(m) == nil {
			return "", &Error{Code: CodeNoOwnServer, Field: "members", Detail: "unknown server"}
		}
		if seen[m] {
			return "", &Error{Code: CodeInvalidSettings, Field: "members", Detail: "a server is in the group twice"}
		}
		seen[m] = true
	}
	if g.Name == "" {
		g.Name = fmt.Sprintf("Group %d", len(e.st.Groups)+1)
	}
	if g.ID == "" {
		g.ID = newID()
		e.st.Groups = append(e.st.Groups, g)
	} else if old := e.groupLocked(g.ID); old != nil {
		*old = g
	} else {
		return "", newErr(CodeNoChain, errors.New("unknown group"))
	}
	if err := e.persist(); err != nil {
		return "", newErr(CodeInternal, err)
	}
	if e.activeUsesGroupLocked(g.ID) {
		return g.ID, e.restartIfRunningLocked()
	}
	return g.ID, nil
}

func (e *Engine) activeUsesGroupLocked(id string) bool {
	c := e.activeChainLocked()
	if c == nil {
		return false
	}
	for _, h := range c.Hops {
		if h.Kind == HopGroup && h.Group == id {
			return true
		}
	}
	return false
}

// DeleteGroup removes a group. A group used by a chain is not deleted (CodeServerInUse, the chain names in
// Detail). Deleting the selected group selects the first chain.
func (e *Engine) DeleteGroup(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	g := e.groupLocked(id)
	if g == nil {
		return nil
	}
	if used := e.groupInfoLocked(g).UsedIn; len(used) > 0 {
		return &Error{Code: CodeServerInUse, Detail: strings.Join(used, ", ")}
	}
	out := e.st.Groups[:0]
	for _, x := range e.st.Groups {
		if x.ID != id {
			out = append(out, x)
		}
	}
	e.st.Groups = out
	delete(e.st.Tests, testKey(GroupRef+id, ""))
	if e.st.ActiveGroup != id {
		return e.persist()
	}
	e.selectFallbackLocked()
	if err := e.persist(); err != nil {
		return err
	}
	return e.restartOrStopLocked()
}

// SetActiveGroup selects a group on its own (no chain) and restarts a running proxy.
func (e *Engine) SetActiveGroup(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.groupLocked(id) == nil {
		return newErr(CodeNoChain, errors.New("unknown group"))
	}
	if e.st.ActiveGroup == id {
		return nil
	}
	e.st.ActiveChain, e.st.ActiveServer, e.st.ActiveGroup = "", "", id
	if err := e.persist(); err != nil {
		return err
	}
	return e.restartIfRunningLocked()
}

// groupsUsingLocked returns the names of the groups that contain server id.
func (e *Engine) groupsUsingLocked(id string) []string {
	var names []string
	for _, g := range e.st.Groups {
		for _, m := range g.Members {
			if m == id {
				names = append(names, g.Name)
				break
			}
		}
	}
	return names
}
