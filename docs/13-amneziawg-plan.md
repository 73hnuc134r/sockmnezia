# 13 · AmneziaWG support and chaining through it (plan)

Status: planned, not started. Estimate: about a week of focused work, plus a small chore on every Xray update.

## Goal

AmneziaWG (AWG) servers as hops like any other own server: alone, anywhere in a chain, as group members, with the
same security policy. Optionally, Amnezia Premium over AWG instead of VLESS.

## Approach: AWG inside Xray (a small Xray fork)

Xray has a WireGuard outbound built on `golang.zx2c4.com/wireguard`. AWG is a fork of that library
(`github.com/amnezia-vpn/amneziawg-go`) that adds the obfuscation settings: junk packets (`Jc`, `Jmin`, `Jmax`),
padding (`S1`, `S2`, newer `S3`, `S4`), header values (`H1`–`H4`) and, in newer versions, `I1`–`I5`.

- The fork cannot be swapped in with a `replace` directive (it declares another module path), and Xray's WireGuard
  config (`secretKey`, `address`, `peers`, `mtu`, `reserved`) has no fields for the AWG settings.
- So: a small Xray fork (our repository, `go.mod` `replace` → the fork): the WireGuard outbound imports
  `amneziawg-go`, and `infra/conf/wireguard.go` accepts the AWG fields and passes them to the device's IPC config.
  A few hundred lines; rebased on each Xray update.
- Rejected alternative: `amneziawg-go` + gVisor netstack outside Xray, glued to Xray as an in-process dialer. No
  fork, but chaining in both directions becomes custom code (AWG's UDP through earlier Xray hops, later Xray hops
  through the AWG netstack).

## Chaining

Inside Xray an AWG hop is one more outbound, so `xrayconf.route` mostly works as is:

- **AWG first, other hops after it:** later hops dial their servers through the WireGuard tunnel (dialerProxy to
  the WG outbound, TCP over its netstack). Works like any chain today.
- **AWG after another hop (VLESS → AWG):** WireGuard is UDP, so the previous hop must carry UDP: VLESS, Trojan,
  Shadowsocks and Amnezia's VLESS can; HTTP proxies cannot. `links.CheckChainable` gets a UDP check for the hop
  before an AWG hop (a new chain error), like the existing impossible-combination checks.
- **Groups:** AWG servers can be group members (probes go through the WG outbound like any path).
- **Security:** the locked rules (private destinations, local names) are in routing, before any outbound, so they
  apply unchanged. Explicit tests for an AWG hop: private destinations blocked through it, fail-closed when its
  server is down, no listening port opened by the WG outbound (`noKernelTun` / userspace only).

## Amnezia Premium over AWG (optional)

The gateway already serves AWG configs: `service_protocol: "awg"` with a WireGuard public key in `public_key`
instead of the VLESS UUID (docs/03). Needs a key pair per install (stored like the identity), parsing the returned
AWG config into an Amnezia hop, a per-chain or global VLESS/AWG choice, and manual testing against the real gateway
(tests and CI never contact it).

## Work breakdown

| Part | Effort |
|---|---|
| Xray fork: AWG library and config fields; link `proxy/wireguard` in `runner/features.go` (D7 left WireGuard out on purpose: record the change in DECISIONS) | 1–2 days |
| `links`: parse wg-quick `.conf` with the AWG keys and AWG configs inside `vpn://`; `Format` exports `.conf` text (WireGuard has no standard share link); AWG in the sharing blocks | ~1 day |
| `xrayconf`: AWG hop, UDP check for the previous hop, Audit (allowed WG settings, no kernel TUN, no listening), tests | ~1 day |
| `runner/integration_test.go`: an in-process AWG server on loopback (both ends userspace), chains AWG → VLESS and VLESS → AWG, blocking, fail-closed | 0.5–1 day |
| UI (both apps): AWG pill, import, a small editor (keys, endpoint, address, MTU, keepalive; obfuscation values imported, shown read-only or in an advanced section) | ~1 day |
| Optional: Amnezia over AWG through the gateway | 1–2 days |

## First step: a one-day spike

Patch Xray's WireGuard outbound to `amneziawg-go`, run an in-process AWG server, and pass a request through an AWG
hop on loopback, then through VLESS → AWG. This settles the biggest unknown (the fork and library fit) before the
rest.

## Risks and open questions

- **Protocol versions:** AWG has had several versions of the obfuscation settings (1.0, then `S3/S4`, `I1–I5`);
  the library must match the servers. Check what Amnezia's servers and common self-hosted setups (amnezia-wg
  installers, the Amnezia client's self-hosted mode) run before picking the library version; keep unknown keys
  from a `.conf` as an import error, not silently dropped.
- **Speed:** Xray's WireGuard runs TCP in a userspace netstack; slower than kernel WireGuard, fine for browsing
  and video on a phone.
- **Size:** a few MB more in the AAR and the desktop binary.
- **Blocking:** whether AWG survives DPI in Russia better than VLESS + Reality depends on the version and the
  operator; the gain is mainly one more option.
- **Maintenance:** the Xray fork must be rebased on every Xray update (CI should build against it the same way).
