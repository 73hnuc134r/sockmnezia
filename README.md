# sockmnezia

Route your traffic through **chains of proxy servers**: your **Amnezia Premium** subscription and/or **your own
Xray-compatible servers**, in any order. Use it as a password-protected **local SOCKS5/HTTP proxy**, or for the
whole device: a **VPN** on Android, the **system proxy** or **TUN** on the desktop. Unofficial; not affiliated with
Amnezia. Use only your own subscription key.

**Download:** [Android releases](https://github.com/73hnuc134r/sockmnezia/releases?q=v1&expanded=true) ·
[Desktop releases (Windows, Linux)](https://github.com/73hnuc134r/sockmnezia/releases?q=desktop&expanded=true)

- **Android 8+:** `arm64-v8a` fits most phones, the plain `.apk` fits all.
- **Windows 10/11:** the `setup.exe` installer, or the portable `.zip`.
- **Linux (x64):** `.deb`, `.rpm` or `.tar.gz`.

Both apps check GitHub for new versions and update in place. English and Russian.

<img src="docs/screenshots/desktop-connect.png" alt="Desktop: Connect, with the mode menu open" width="820">

## Features

### Chains, groups, servers

- **Chains of hops.** Build a chain like *home server → Amnezia → VPS*: each hop is reached through the one before
  it, and the last one is the exit websites see. Up to 5 hops; Amnezia can be anywhere in the chain or not used at
  all. Save as many chains as you like, or connect through a single server.
- **Server groups (failover).** Put 2–8 of your servers in a group and use it like one server, alone or as a hop
  in a chain. The app probes the members and sends traffic through the **fastest** live one (or **any** live one);
  when one goes down, connections move to another by themselves. Importing an Xray config with a balancer creates
  a group.
- **Your own servers.** VLESS (Reality, XHTTP, Vision, gRPC, WS…), VMess, Trojan, Shadowsocks, SOCKS and HTTP, from
  share links, QR codes or Xray outbound JSON, or entered field by field. Servers are listed by host, each with
  its protocol, security, transport and port; plain-TCP Reality (often throttled) is flagged.
- **Amnezia Premium.** Takes your subscription key (`vpn://…`), talks to Amnezia's gateway like the official client
  and runs the relay it returns. Location picker with "find fastest". The gateway can be reached through one of
  your servers.

<img src="docs/screenshots/desktop-servers.png" alt="Desktop: servers and chains, with the chain editor" width="820">

### Checking and testing

- **Ping pills** on every chain, group and server: exit country and latency. Click (tap) to test, long-press for
  the exit IP. **Test all** checks everything without disturbing the running connection, one test per server at a
  time so no host sees a burst.
- **Connection status** with the exit address and country; a warning when sites see the same address you connect
  to (the exit is the entry, so apps that compare them may notice a proxy).

### How apps use it

- **Android:** *Proxy* for apps set up for SOCKS5/HTTP, or *VPN* for the whole phone or only the apps you choose.
  VPN DNS is configurable (public resolvers through the chain, DNS-over-HTTPS, or your own); the local network can
  bypass it; Android's Always-on VPN and "Block connections without VPN" work, and the app shows whether they are
  on. The proxy ports can be closed while the VPN runs. Quick Settings tile and start on boot.
- **Desktop:** *SOCKS5* (only apps you set up), *System proxy* (Windows / GNOME / KDE settings, restored when you
  quit) or *TUN* (all traffic, also tools that ignore proxy settings; DNS over HTTPS through the chain). TUN runs in
  a small system service, installed with one administrator prompt; the app itself never runs elevated. Tray icon
  coloured by state, with start/stop and the chain switcher.

### Routing, statistics, sharing

- **Routing.** v2rayNG-style rules (domains, IPs, geosite/geoip, ports) to proxy, send directly or block, with
  presets, import/export and a "where does it go?" tester. Geo files download with progress and can update weekly.
- **Statistics.** Traffic per day for today, 7 or 30 days, per chain and server, and what went around the proxy by
  your rules. A session log: when each run started and ended, through what, and how much it moved. Kept on the
  device only.
- **Sharing.** A server as a standard link or QR code; a chain or group as a block of links any app can read (Amnezia
  stays a placeholder: whoever imports it uses their own subscription); a chain as Xray JSON; or everything at once
  to move to another device. Imports show a preview first; Ctrl+V anywhere imports on the desktop.

<img src="docs/screenshots/desktop-routing.png" alt="Desktop: routing rules and the where-does-it-go tester" width="820">

## Secure by default

- **Fail-closed.** If a hop is down, traffic stops. It never falls back to a shorter chain or a direct connection;
  a group with every member down blocks too. In TUN mode nothing leaves around the chain even while it is stopped.
- **Locked-down proxy.** A password is always required (random, editable), on a random non-standard port, on
  loopback only (LAN sharing is opt-in). UDP is off by default; there is no management API.
- **Private destinations blocked.** Private and loopback addresses and local names are always blocked inside the
  proxy, so a site can't reach your network through it.
- **Secrets stay secret.** Keys and configs are encrypted at rest (Android Keystore, Windows DPAPI, the Linux
  keyring) and never logged.

These rules live in the config builder (`core/xrayconf`) and are checked on every start, not in the UI. Details:
[`docs/PLAN.md` §4](docs/PLAN.md), [`docs/DECISIONS.md`](docs/DECISIONS.md).

## Command line

The same core (chains, servers, groups, sharing, routing, geo files) as a CLI: `core/cmd/sockmnezia`, for Linux,
Windows, macOS and Termux.

## Repository

| Path | What |
|---|---|
| `core/` | Go core: gateway client, config builder with the security policy, embedded Xray-core, share links, engine, CLI, gomobile API |
| `android/` | Kotlin / Jetpack Compose app (Material 3) |
| `desktop/` | Desktop app: Wails v3 (Go + Svelte in the OS webview), TUN service; see [`desktop/README.md`](desktop/README.md) |
| `tool/` | Build, packaging, UI strings (`strings.py`, English and Russian), changelogs |
| `docs/01…08` | Research: key format, gateway protocol, Xray config shape, risks |
| `docs/09…13` | Chains and sharing; desktop app; Android VPN mode; server groups; AmneziaWG plan |
| `docs/PLAN.md`, `docs/DECISIONS.md` | Plan and decision log |
| `docs/RELEASING.md` | CI and releases (the two apps are released separately) |
| `reference/` | Throw-away reference implementations of the protocol (executable spec) |

Build: `cd core && go test -race ./...`; Android: `bash tool/build-aar.sh` (needs the NDK), then
`cd android && ./gradlew assembleDebug`; desktop: see [`desktop/README.md`](desktop/README.md). Changes are listed
in [`CHANGELOG.md`](CHANGELOG.md) (Android) and [`desktop/CHANGELOG.md`](desktop/CHANGELOG.md).

## Ground rules

- Never commit keys, configs, UUIDs or server addresses (gitleaks runs on every push).
- Only a user's **own** subscription key is ever used; nothing here shares or scrapes keys, and a shared chain
  never contains the Amnezia config.
- The gateway is contacted only on user action or when a cached config is older than 24 h; one identity per
  install.

License: MIT. Xray-core is MPL-2.0; ZXing (QR codes) is Apache-2.0.
