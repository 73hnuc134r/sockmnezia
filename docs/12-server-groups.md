# 12 · Server groups (failover / balancing)

Status: plan, not started. Follow-up to D45.

## Goal

Let a hop be a **group** of servers instead of one server. Xray keeps the group healthy by itself: it probes the
members and sends traffic only through live ones (fastest or any). If one server goes down, connections move to
another with no action from the user. This is the setup operators hand out as one config with `observatory` +
`routing.balancers`; today our import keeps only its first server.

## What the user sees

- **Servers & chains:** a group shows as its own row in a host-like island ("Group · 3 servers"), with each
  member's pills and its latest probe result (alive / dead, delay). Tap a member to edit it as before.
- **Creating a group:** "Add → New group": name, pick servers (own servers only; Amnezia can't be a member),
  strategy: *Fastest* (default) or *Any live one*. Also offered when a chain hop is added ("Server or group").
- **Import:** a full Xray config with a balancer becomes a group of its outbounds (plus the servers themselves),
  named after the config / its remarks. A plain link list stays as before.
- **In chains:** a group is used like a server in the chain editor. The Home hop rail shows the group with the
  member currently in use ("via vps-b").
- **Status check:** the exit check reports which member carried it.

## Config (`xrayconf`)

- **Members:** one outbound per member, tags `hopN-mK`.
- **Exit or only hop (phase 1):** a routing balancer `hopN` over `hopN-*`, strategy `leastPing` or `random`, the
  final rule points at the balancer (`balancerTag`) instead of an outbound tag. Earlier hops are reached through
  `dialerProxy` on each member, as today.
- **Group in the middle of a chain (phase 2):** `dialerProxy` must name an outbound, not a balancer. The next hop is
  therefore copied once per member of the group (`hop{N+1}@m1`, `hop{N+1}@m2`, ...) and the balancer goes over the
  copies. With a group followed by another group the copies multiply (m × n): capped, e.g. at 16 outbounds.
- **Fallback:** `fallbackTag` is always `block` (blackhole). Never `direct`: until the first probe completes
  Xray sends everything to the fallback, and a `freedom` fallback would leak traffic past the chain (the exact
  pitfall in the D45 source). With all members down, traffic stops (fail-closed, as everywhere).
- **Observatory:** `burstObservatory` with `subjectSelector` = the group's member tags, probe URL = the app's
  connectivity-check URL (`https://www.google.com/generate_204` or the exit-IP URL setting), `pingConfig`:
  interval 3 min (Android) / 1 min (desktop), timeout 5 s, sampling 2. One observatory per config, all groups'
  members in its selector.
- **Linking:** `app/observatory` and `app/observatory/burst` are added to `runner/features.go`; the balancer
  strategies are in `app/router`. The observatory has no API/command port of its own (we still link no commander).
- **Audit:** allow `observatory`/`burstObservatory` with only the keys above, `routing.balancers` whose selectors
  match only hop outbounds and whose `fallbackTag` is `block`, and rules with `balancerTag`. Tests: a fallback to
  `direct`, a selector reaching `direct`/`dns-out`, a probe URL to a LAN address are rejected.

## Core (`engine`)

- **State:** `Group{ID, Name, Members []serverID, Strategy}`; a chain hop gets `Kind: HopGroup, Group: id`.
  Validation: 2–8 members, own servers only, a server may be in several groups; deleting a server used by a group
  works like deleting one used by a chain (refused while used, or removed from the group if ≥ 2 remain: decide).
- **Status:** `HopInfo` for a group carries its members; the active member comes from the observatory
  (`observatory.GetObservation` through the in-process instance; for the desktop TUN service, added to the
  service protocol).
- **Tests:** "Test" on a group tests each member (taking turns per host, D45) and the group as a whole.
- **Share/import:** a group shares as a block of member links plus a `sockmnezia://group` header (like chains,
  D-share format); `links.Parse` of a full config with balancers returns the group.
- **Stats and sessions:** keyed by the group (`group:<id>`), the session's hop names list the group name.

## Apps

- Android: group rows and editor (Select screen, chain editor picker, Home rail), strings in `tool/strings.py`.
- Desktop: the same in Servers & chains and Connect; bindings regenerated.

## Battery and network

Each member is probed once per interval (a small HTTPS request through it): with 3 members every 3 minutes that
is about one request a minute, negligible next to keeping the tunnel open. Probes start spread out, not in a burst
(D45), and stop with the proxy.

## Phases and size

1. Groups as the exit or only hop: state, xrayconf + audit + tests, observatory linking, Android and desktop UI,
   import of configs with a balancer. About a day.
2. Groups in the middle of a chain (copied next hops, the m × n cap). About half a day.
3. Optional: subscription URLs for own servers/groups (fetch and refresh a config like the operator's, through
   the chain), about half a day to a day.

## Open questions for the owner

- Deleting a server that is in a group: refuse (like chains) or drop it from the group?
- Default strategy: *Fastest* (moves traffic when delays change) or *Any live one* (stays put, changes only on
  failure)? Proposed: Fastest.
- Probe URL: a fixed connectivity-check endpoint, or the user's exit-IP URL setting?
