package engine

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/nuc134r/sockmnezia/core/links"
	"github.com/nuc134r/sockmnezia/core/xrayconf"
)

// Sharing (docs/09-multihop-redesign.md §3). A chain is shared as text: a header line, then one standard
// share link per hop, phone first. Other apps import the links as separate servers; sockmnezia rebuilds
// the chain. Amnezia is never exported: its config holds this subscription's per-device credentials, so it
// is a placeholder line that the receiver's own subscription fills.
const (
	ChainHeader        = "sockmnezia://chain"
	AmneziaPlaceholder = "sockmnezia://amnezia"
	// GroupHeader starts a shared group (its member links follow); GroupHopLine is a group inside a chain, with
	// its members' links inline (D46).
	GroupHeader  = "sockmnezia://group"
	GroupHopLine = "sockmnezia://grouphop"
)

// groupQuery is the name and strategy of a group as header parameters.
func groupQuery(g *Group) string {
	return "?v=1&name=" + url.QueryEscape(g.Name) + "&strategy=" + url.QueryEscape(g.Strategy)
}

// shareGroupHopLocked is one chain line for a group hop: the members' links, base64url-encoded JSON.
func (e *Engine) shareGroupHopLocked(id string) (string, error) {
	g := e.groupLocked(id)
	if g == nil {
		return "", newErr(CodeNoChain, errors.New("unknown group"))
	}
	var members []string
	for _, m := range g.Members {
		s := e.serverLocked(m)
		if s == nil || s.Server == nil {
			return "", newErr(CodeNoOwnServer, errors.New("unknown server"))
		}
		members = append(members, shareServerLocked(s))
	}
	b, _ := json.Marshal(members)
	return GroupHopLine + groupQuery(g) + "&members=" + base64.RawURLEncoding.EncodeToString(b), nil
}

// shareGroupLocked is a group as a block: the header, then one member link per line.
func (e *Engine) shareGroupLocked(g *Group) ([]string, error) {
	lines := []string{GroupHeader + groupQuery(g)}
	for _, m := range g.Members {
		s := e.serverLocked(m)
		if s == nil || s.Server == nil {
			return nil, newErr(CodeNoOwnServer, errors.New("unknown server"))
		}
		lines = append(lines, shareServerLocked(s))
	}
	return lines, nil
}

// ShareGroup returns a saved group as text: a header line, then its servers' links (contains credentials).
func (e *Engine) ShareGroup(id string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	g := e.groupLocked(id)
	if g == nil {
		return "", newErr(CodeNoChain, errors.New("unknown group"))
	}
	lines, err := e.shareGroupLocked(g)
	if err != nil {
		return "", err
	}
	return strings.Join(lines, "\n") + "\n", nil
}

// chainLinesLocked is a chain as share lines: the header, then one line per hop.
func (e *Engine) chainLinesLocked(c *Chain) ([]string, error) {
	lines := []string{ChainHeader + "?v=1&name=" + url.QueryEscape(e.chainNameLocked(c))}
	for _, h := range c.Hops {
		switch h.Kind {
		case HopAmnezia:
			lines = append(lines, AmneziaPlaceholder)
		case HopGroup:
			l, err := e.shareGroupHopLocked(h.Group)
			if err != nil {
				return nil, err
			}
			lines = append(lines, l)
		default:
			s := e.serverLocked(h.Server)
			if s == nil || s.Server == nil {
				return nil, newErr(CodeNoOwnServer, errors.New("unknown server"))
			}
			lines = append(lines, shareServerLocked(s))
		}
	}
	return lines, nil
}

// Share formats.
const (
	ShareLinks = "links" // header + one link per hop (default)
	ShareXray  = "xray"  // Xray outbounds JSON with dialerProxy (chains of own servers only)
)

// shareServerLocked returns a server's share link (named as saved), or its outbound JSON when no link can
// describe it exactly.
func shareServerLocked(s *OwnServer) string {
	if link, err := links.Format(s.Server.Outbound, s.Name); err == nil {
		return link
	}
	b, _ := json.Marshal(s.Server.Outbound)
	return string(b)
}

// ShareServer returns the share link of a saved server (contains its credentials).
func (e *Engine) ShareServer(id string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := e.serverLocked(id)
	if s == nil || s.Server == nil {
		return "", newErr(CodeNoOwnServer, errors.New("unknown server"))
	}
	return shareServerLocked(s), nil
}

// ShareChain returns a saved chain as text (ShareLinks) or as Xray outbounds JSON (ShareXray; refused for
// a chain with Amnezia, whose config must not leave the device).
func (e *Engine) ShareChain(id, format string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	c := e.chainLocked(id)
	if c == nil {
		return "", newErr(CodeNoChain, errors.New("unknown chain"))
	}
	switch format {
	case ShareXray:
		if amneziaIndex(c) >= 0 {
			return "", &Error{Code: CodeInvalidSettings, Field: "format", Detail: "a chain with Amnezia cannot be exported as Xray JSON"}
		}
		hops, err := e.hopsLocked(c, nil)
		if err != nil {
			return "", err
		}
		outs, _, err := xrayconf.Outbounds(hops)
		if err != nil {
			return "", Classify(err)
		}
		b, _ := json.MarshalIndent(map[string]any{"outbounds": outs}, "", "  ")
		return string(b), nil
	case ShareLinks, "":
		lines, err := e.chainLinesLocked(c)
		if err != nil {
			return "", err
		}
		return strings.Join(lines, "\n") + "\n", nil
	}
	return "", &Error{Code: CodeInvalidSettings, Field: "format", Detail: "unknown format"}
}

// ShareAll returns every saved server and chain as one text (contains credentials): first the servers that
// are in no chain, one link per line, then each chain as in ShareChain. Import reads it back; other apps import
// the links. Amnezia stays a placeholder.
func (e *Engine) ShareAll() (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	inUse := map[string]bool{}
	for _, c := range e.st.Chains {
		for _, h := range c.Hops {
			inUse[h.Server] = true
		}
	}
	for _, g := range e.st.Groups {
		for _, m := range g.Members {
			inUse[m] = true
		}
	}
	var lines []string
	for i := range e.st.Own {
		if s := &e.st.Own[i]; s.Server != nil && !inUse[s.ID] {
			lines = append(lines, shareServerLocked(s))
		}
	}
	for i := range e.st.Groups {
		l, err := e.shareGroupLocked(&e.st.Groups[i])
		if err != nil {
			return "", err
		}
		lines = append(lines, l...)
	}
	for i := range e.st.Chains {
		l, err := e.chainLinesLocked(&e.st.Chains[i])
		if err != nil {
			return "", err
		}
		lines = append(lines, l...)
	}
	if len(lines) == 0 {
		return "", newErr(CodeNoOwnServer, errors.New("nothing saved"))
	}
	return strings.Join(lines, "\n") + "\n", nil
}

// ImportResult describes what Import added (or would add, in a dry run).
type ImportResult struct {
	Chain        string   `json:"chain,omitempty"`    // name of the imported chain, when the text has exactly one
	ChainID      string   `json:"chain_id,omitempty"` // set after a real import of exactly one chain
	Chains       []string `json:"chains"`             // names of the chains that will be / were added
	KnownChains  []string `json:"known_chains"`       // chains already saved with the same hops (not duplicated)
	Hops         int      `json:"hops,omitempty"`     // hops of the one chain
	NewServers   []string `json:"new_servers"`        // names of servers that will be / were added
	KnownServers []string `json:"known_servers"`      // names of saved servers the text refers to (reused, not duplicated)
	NeedsAmnezia bool     `json:"needs_amnezia"`      // a chain has an Amnezia hop but no subscription is set up
	Groups       []string `json:"groups"`             // names of the groups that will be / were added (D46)
	KnownGroups  []string `json:"known_groups"`       // groups already saved with the same servers
}

// Import reads shared text: one or more server links / one Xray outbound JSON, a chain (header line, then its
// hops), or everything at once (ShareAll: links, then chains). Servers already saved (same outbound) are reused
// instead of duplicated. With dryRun nothing is saved. Every chain is validated before anything is written,
// so a failed import leaves nothing behind.
func (e *Engine) Import(text string, dryRun bool) (ImportResult, error) {
	res := ImportResult{Chains: []string{}, KnownChains: []string{}, NewServers: []string{}, KnownServers: []string{},
		Groups: []string{}, KnownGroups: []string{}}
	text = strings.TrimSpace(text)
	var lines []string
	if strings.HasPrefix(text, "{") {
		if g := balancedConfigLines(text); g != nil {
			lines = g // a full Xray config balancing between servers: their group
		} else {
			lines = []string{text} // one (possibly pretty-printed) JSON outbound
		}
	} else {
		for _, l := range strings.Split(text, "\n") {
			if l = strings.TrimSpace(l); l != "" {
				lines = append(lines, l)
			}
		}
	}
	if len(lines) == 0 {
		return res, newErr(CodeInvalidLink, errors.New("nothing to import"))
	}

	// Blocks: the lines before the first chain header are loose servers; each header starts a chain.
	type block struct {
		chain, group bool
		name         string
		strategy     string
		lines        []string
	}
	blocks := []block{{}}
	for _, l := range lines {
		if strings.HasPrefix(l, ChainHeader) || strings.HasPrefix(l, GroupHeader+"?") {
			u, err := url.Parse(l)
			if err != nil {
				return res, newErr(CodeInvalidLink, fmt.Errorf("bad header: %v", err))
			}
			q := u.Query()
			b := block{name: strings.TrimSpace(q.Get("name")), strategy: q.Get("strategy")}
			if strings.HasPrefix(l, ChainHeader) {
				b.chain = true
			} else {
				b.group = true
			}
			blocks = append(blocks, b)
			continue
		}
		blocks[len(blocks)-1].lines = append(blocks[len(blocks)-1].lines, l)
	}

	type item struct {
		amnezia bool
		srv     *links.Server
		line    string
		id      string // existing server, or the ID it gets
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	var added []item // new servers, each once
	resolve := func(l string, hop int) (item, error) {
		srv, err := links.Parse(l)
		if err != nil {
			code := CodeInvalidLink
			if errors.Is(err, links.ErrUnsupported) {
				code = CodeUnsupportedLink
			}
			return item{}, &Error{Code: code, Field: fmt.Sprintf("hop%d", hop), Detail: err.Error()}
		}
		it := item{srv: srv, line: l}
		for _, o := range e.st.Own {
			if o.Server != nil && links.SameOutbound(o.Server.Outbound, srv.Outbound) {
				it.id = o.ID
				if !slices.Contains(res.KnownServers, o.Name) {
					res.KnownServers = append(res.KnownServers, o.Name)
				}
				return it, nil
			}
		}
		for _, prev := range added { // the same new server twice in one text is added once
			if links.SameOutbound(prev.srv.Outbound, srv.Outbound) {
				it.id = prev.id
				return it, nil
			}
		}
		it.id = newID()
		added = append(added, it)
		res.NewServers = append(res.NewServers, srv.Name)
		return it, nil
	}

	// Groups: an existing group with the same servers and strategy is reused, a new one is added once.
	var groups []Group
	groupFor := func(name, strategy string, ids []string) (id string, known bool) {
		if strategy != GroupAnyLive {
			strategy = GroupFastest
		}
		same := func(g Group) bool {
			return g.Strategy == strategy && len(g.Members) == len(ids) && func() bool {
				for _, m := range ids {
					if !slices.Contains(g.Members, m) {
						return false
					}
				}
				return true
			}()
		}
		for _, g := range e.st.Groups {
			if same(g) {
				return g.ID, true
			}
		}
		for _, g := range groups {
			if same(g) {
				return g.ID, true
			}
		}
		if name == "" {
			name = fmt.Sprintf("Group %d", len(e.st.Groups)+len(groups)+1)
		}
		g := Group{ID: newID(), Name: name, Members: ids, Strategy: strategy}
		groups = append(groups, g)
		res.Groups = append(res.Groups, name)
		return g.ID, false
	}
	resolveGroup := func(name, strategy string, memberLines []string, hop int) (string, []links.Outbound, error) {
		if len(memberLines) < 2 || len(memberLines) > xrayconf.MaxGroup {
			return "", nil, &Error{Code: CodeInvalidLink, Field: fmt.Sprintf("hop%d", hop), Detail: fmt.Sprintf("a group has 2 to %d servers", xrayconf.MaxGroup)}
		}
		var ids []string
		var outs []links.Outbound
		for _, l := range memberLines {
			it, err := resolve(l, hop)
			if err != nil {
				return "", nil, err
			}
			ids = append(ids, it.id)
			outs = append(outs, it.srv.Outbound)
		}
		id, known := groupFor(name, strategy, ids)
		if known {
			for _, g := range append(append([]Group{}, e.st.Groups...), groups...) {
				if g.ID == id && !slices.Contains(res.KnownGroups, g.Name) && !slices.Contains(res.Groups, g.Name) {
					res.KnownGroups = append(res.KnownGroups, g.Name)
				}
			}
		}
		return id, outs, nil
	}

	var chains []Chain
	for _, b := range blocks {
		if b.group {
			if _, _, err := resolveGroup(b.name, b.strategy, b.lines, 1); err != nil {
				return res, err
			}
			continue
		}
		if !b.chain {
			for i, l := range b.lines {
				if l == AmneziaPlaceholder {
					return res, newErr(CodeInvalidLink, errors.New("an Amnezia hop outside a chain"))
				}
				if _, err := resolve(l, i+1); err != nil {
					return res, err
				}
			}
			continue
		}
		if len(b.lines) == 0 {
			return res, newErr(CodeChainEmpty, errors.New("the chain has no hops"))
		}
		var chain Chain
		var hops []xrayconf.Hop
		for i, l := range b.lines {
			if l == AmneziaPlaceholder {
				chain.Hops = append(chain.Hops, ChainHop{Kind: HopAmnezia})
				hops = append(hops, xrayconf.AmneziaHop(stubAmnezia))
				if e.st.Amnezia.Key == "" {
					res.NeedsAmnezia = true
				}
				continue
			}
			if strings.HasPrefix(l, GroupHopLine) {
				u, err := url.Parse(l)
				if err != nil {
					return res, newErr(CodeInvalidLink, fmt.Errorf("bad group hop: %v", err))
				}
				q := u.Query()
				var members []string
				if raw, err := base64.RawURLEncoding.DecodeString(q.Get("members")); err != nil || json.Unmarshal(raw, &members) != nil {
					return res, &Error{Code: CodeInvalidLink, Field: fmt.Sprintf("hop%d", i+1), Detail: "bad group members"}
				}
				id, outs, err := resolveGroup(strings.TrimSpace(q.Get("name")), q.Get("strategy"), members, i+1)
				if err != nil {
					return res, err
				}
				chain.Hops = append(chain.Hops, ChainHop{Kind: HopGroup, Group: id})
				hops = append(hops, xrayconf.GroupHop(outs, ""))
				continue
			}
			it, err := resolve(l, i+1)
			if err != nil {
				return res, err
			}
			chain.Hops = append(chain.Hops, ChainHop{Kind: HopServer, Server: it.id})
			hops = append(hops, xrayconf.OwnHop(it.srv.Outbound))
		}
		if _, _, err := xrayconf.Outbounds(hops); err != nil {
			return res, Classify(err)
		}
		chain.Name = b.name
		if known := e.sameChainLocked(chain.Hops); known != nil {
			res.KnownChains = append(res.KnownChains, e.chainNameLocked(known))
			continue
		}
		chains = append(chains, chain)
		res.Chains = append(res.Chains, b.name)
	}
	if len(chains) == 1 {
		res.Chain, res.Hops = chains[0].Name, len(chains[0].Hops)
	}
	if dryRun {
		return res, nil
	}

	for _, it := range added {
		e.st.Own = append(e.st.Own, OwnServer{ID: it.id, Name: it.srv.Name, Link: it.line, Server: it.srv})
	}
	e.st.Groups = append(e.st.Groups, groups...)
	for i := range chains {
		chain := chains[i]
		chain.ID = newID()
		if chain.Name == "" {
			chain.Name, chain.AutoName = e.defaultChainNameLocked(&chain), true
		}
		e.st.Chains = append(e.st.Chains, chain)
		if e.activeChainLocked() == nil {
			e.st.ActiveChain = chain.ID
		}
		res.Chains[i] = chain.Name
		if len(chains) == 1 {
			res.ChainID, res.Chain = chain.ID, chain.Name
		}
	}
	if err := e.persist(); err != nil {
		return res, newErr(CodeInternal, err)
	}
	return res, nil
}

// sameChainLocked finds a saved chain with exactly these hops.
func (e *Engine) sameChainLocked(hops []ChainHop) *Chain {
	for i := range e.st.Chains {
		if slices.Equal(e.st.Chains[i].Hops, hops) {
			return &e.st.Chains[i]
		}
	}
	return nil
}

// balancedConfigLines recognizes a full Xray config that balances between servers (routing.balancers, the
// operator setup in D45/D46): it returns a group header and one JSON line per server the first balancer
// selects (proxy outbounds only), or nil when the text is anything else.
func balancedConfigLines(text string) []string {
	var cfg struct {
		Remarks   string           `json:"remarks"`
		Outbounds []map[string]any `json:"outbounds"`
		Routing   struct {
			Balancers []struct {
				Selector []string `json:"selector"`
				Strategy struct {
					Type string `json:"type"`
				} `json:"strategy"`
			} `json:"balancers"`
		} `json:"routing"`
	}
	if json.Unmarshal([]byte(text), &cfg) != nil || len(cfg.Routing.Balancers) == 0 {
		return nil
	}
	b := cfg.Routing.Balancers[0]
	strategy := GroupFastest
	if b.Strategy.Type == xrayconf.StrategyAnyLive || b.Strategy.Type == "roundRobin" {
		strategy = GroupAnyLive
	}
	lines := []string{GroupHeader + "?v=1&name=" + url.QueryEscape(strings.TrimSpace(cfg.Remarks)) + "&strategy=" + strategy}
	for _, o := range cfg.Outbounds {
		tag, _ := o["tag"].(string)
		switch o["protocol"] {
		case "vless", "vmess", "trojan", "shadowsocks", "socks", "http":
		default:
			continue
		}
		for _, p := range b.Selector {
			if strings.HasPrefix(tag, p) {
				// The members are reached directly: a dialerProxy to another outbound of that config is dropped.
				if ss, _ := o["streamSettings"].(map[string]any); ss != nil {
					if so, _ := ss["sockopt"].(map[string]any); so != nil {
						delete(so, "dialerProxy")
					}
				}
				one, _ := json.Marshal(o)
				lines = append(lines, string(one))
				break
			}
		}
	}
	if len(lines) < 3 {
		return nil // fewer than two servers: not a group
	}
	return lines
}
