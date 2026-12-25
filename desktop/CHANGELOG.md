# Desktop changelog

Each `## <version>` section becomes the GitHub release notes for the `desktop-v<version>` tag
(`tool/changelog.sh <version> desktop`). The Android app has its own changelog (`CHANGELOG.md`). Write for people
using the app.

## 0.2.2

- System proxy mode: traffic that apps sent through the system proxy wasn't counted, so the live speed showed
  0 B/s and nothing was recorded in Statistics. It's counted now.
- System proxy mode: if Windows (or the desktop) refused the proxy settings once, for example right after boot,
  the app never tried again. It now retries every 30 seconds until it works.

## 0.2.1

- Windows: "System proxy" mode still failed with "The parameter is incorrect" in 0.2.0. The app now leaves out the
  IPv6 entries Windows can't take, and if Windows still refuses, sets the proxy with a shorter list of addresses
  that skip it. If it fails anyway, the message says which setting Windows refused.

## 0.2.0

- Windows: "System proxy" mode could fail with "The parameter is incorrect" and leave the system settings unchanged.

## 0.1.22

- Checking a server now also tells apart a server that connects but stops sending data after the first few
  kilobytes (a common way connections get throttled): its pill shows "stalls" in amber instead of a time, and the
  tooltip explains it. Such a server passes a quick check but pages and downloads hang on it.

## 0.1.21

- TUN mode: names of sites your rules send directly are looked up directly too (by default with Yandex DNS),
  so they get addresses that suit where you are and `geoip` rules match them. Everything else is still looked up
  through the tunnel. Fixes direct sites that were slow or didn't open in TUN mode.
- TUN mode: lookups answer with IPv4 addresses only, unless you turn IPv6 on. Sites with IPv6 no longer fail when
  a server in the chain has no IPv6.
- Settings → Local proxy: a new "Name lookups in TUN mode" section to choose the lookup servers for the tunnel and
  for direct sites, turn direct lookups off, and allow IPv6.
- TUN mode: updated geo files are picked up right away (before, the TUN service kept the old ones until the
  next restart).

## 0.1.20

- Linux TUN mode: servers given by a domain name connect again. The name was looked up through the tunnel that
  wasn't up yet, so nothing connected and the whole machine was cut off; the TUN service now looks it up outside
  the tunnel (and remembers the answer for when the network isn't up yet, e.g. at boot).
- Linux TUN mode: works whatever priority the system gives its own default route (on some systems traffic went
  around the tunnel and was blocked).
- The note shown while switching modes no longer says "Windows" on Linux.

## 0.1.19

- Closing the window keeps sockmnezia running in the tray by default, on Linux too (you can turn it off in
  Settings).
- Servers: clicking or double-clicking a row no longer switches to it. Each row has a ⋮ menu, also opened by a
  right-click, with Make current, Check, Share, Edit and Delete.
- The Switch button next to Start is gone, and so are "Connect through this server" and the "Use this chain" /
  "Use this group" buttons in the editors.

## 0.1.18

- Connect shows only the chain and its traffic; "How apps use it" is gone (the mode menu describes each mode, and
  its warnings show under the chain), and the proxy link with its copy buttons moved to Settings → Local proxy.
- Servers: the list takes the whole width, with the filter right above it; the editor slides over the list's right
  side (✕ or Esc closes it). Hosts start open.
- Messages appear in the top right corner and have a ✕ to close them.
- Settings is the last item in the side menu instead of sitting at the bottom.
- Linux: the window shows the app's icon (not a generic one), and the tray tooltip says "sockmnezia", not "Wails".
- Countries of servers with a domain name show up reliably: a name that couldn't be looked up (no network yet, or
  TUN mode blocking everything while stopped) is tried again when the proxy starts, and the list refreshes when an
  answer arrives late.
- A failed ping says why when you point at it; the tray tooltip names a group's server in use.
- The "Subscription" tab in Settings is called "Amnezia".

## 0.1.17

- Linux: the app now starts on older distributions too (RHEL 9 and its clones, Fedora 35+, Debian 12). 0.1.16
  stopped with "GLIBC_2.38 not found".
- Updated a library used inside Xray (security fixes; the app does not use the affected feature).

## 0.1.16

- New group mode "First live one": traffic goes through the first server in your order that answers, and moves
  back up as soon as a higher one answers again. Drag servers (or use the arrows) to set the order.
- Picking servers for a group uses the same list as the server picker: grouped by host, with checkboxes and
  the number picked on each host.
- Servers with a domain name show their country too (the name is looked up through the system DNS).
- Hosts open and close faster.

## 0.1.15

- Group checks work while the proxy is stopped (they always failed then); a group check tries every server and
  shows the fastest that answers.
- While a group runs (SOCKS5 and System proxy modes), its hop on Connect shows the server in use and how many answer.

## 0.1.14

- Servers & chains: one compact list with one-line rows (name, protocol pills, port and ping in columns) and
  stronger section and host headers. Hosts fold into one line (click to show their servers); a filter opens them.
- A little space between the status and the mode chip in the action bar.
- No running dot on Connect in the sidebar any more: the status is always on screen.
- Server groups connect reliably: a member is no longer taken out by one slow check (three checks per round, 10 s
  each), and starting waits until a member answers instead of blocking the first requests.
- Group editor: each server shows its last check (country and ping); click it to check again.

## 0.1.13

- The mode (SOCKS5, System proxy, TUN) is now a small chip at the end of the status in the action bar; it opens a
  menu with a line about each mode.
- Statistics: sessions in TUN mode are labelled "TUN" (was "VPN").

## 0.1.12

- TUN mode works: names didn't resolve (the DNS server the app sets for the TUN was blocked by the rule against
  local addresses), so apps reported no internet.
- The action bar is on every page, across the whole width: connection status (click to check the exit), how apps
  use the proxy, Switch and Start/Stop. The mode is chosen there; "Off" is now called "SOCKS5".
- The app no longer freezes while TUN mode is being set up: the tray (icon and menu), Stop and Quit used to wait
  until the administrator prompt was answered and the TUN service started or gave up, a few minutes when it failed.
- Windows: the installer closes a running copy itself (closing its window only hid it to the tray, so setup asked
  you to close the app); the system proxy settings are restored as on a normal quit.

## 0.1.11

- In-app updates: when a new version is out, "Update now" (on Connect and in Settings → Updates) downloads it
  through the proxy, checks it against the release's checksums, installs it and restarts the app; a proxy that was
  running starts again. Installed copies run the new installer silently, portable copies replace their program
  file, .deb/.rpm installs ask for administrator rights once. If TUN mode is on, the TUN service is updated the
  next time it starts (one administrator prompt). Updating from 0.1.10 still goes through the release page.
- Windows: TUN mode works. The app checked that the TUN service is the real one in a way Windows only allows
  administrators, so for everyone else the service "did not answer", and the mode buttons stayed disabled for up
  to two minutes. It now asks the service manager for the service's process instead.
- While the mode is switching, a note says Windows may ask for administrator rights (the prompt can be behind the
  window); a switch gives up after one minute instead of two.
- The status bar has two lines (state over the exit or a hint), with the check icon at its right end.
- The tray icon is updated for both light and dark taskbars.

## 0.1.10

- Connect: the status bar spans the chain's column, with Switch and Start/Stop at its right end, and nothing shows
  under it any more.
- Servers: the actions (Test all, Share all, and one Add button for chains, groups, servers and imports) are in the
  page header instead of floating buttons; Routing's Presets and Add rule moved to its header too. "Servers & chains"
  is "Servers" in the side menu, which no longer has the logo.
- Click a ping/country pill to test that chain, group or server; hover it to see the exit IP.
- The active server is highlighted like the active chain; the empty-list hint lines up with its title; a long
  chain or group name no longer pushes the editor's buttons out of view.
- Tray icon shows the state by colour: dashed outline when stopped, teal when running, blue as the system proxy,
  purple in TUN mode, red after an error.
- No browser menu (Inspect, Print, Reload) on right-click any more; text fields keep cut/copy/paste.
- Settings apply as you change them everywhere: the local proxy's fields when you leave them or press Enter (no
  Save button).

## 0.1.9

- Server groups: put 2–8 of your servers in a group and use it like one server, on its own, as a hop in a chain or
  from the tray. The app checks them every minute and sends traffic through a live one (the fastest, or any live
  one); if none answers, traffic stops. New group: Add server → New group.
- Importing a full Xray config that balances between several servers creates a group of them.

## 0.1.8

- After a connection check, Connect warns when sites see the same address you connect to: apps that report your
  IP can get that server blocked. Use a chain whose last server is a different one.
- Test all no longer hits one server with several connections at once: one test per server at a time, in a
  mixed order.
- VLESS + Reality over plain TCP gets an amber "TCP" label (often throttled); hover it for why.

## 0.1.7

- Stats: a session log. Each run with its start and end time, length, the chain or server and its hops (names as
  they were then), mode, and traffic. Kept on this computer only, for 90 days; "Clear" deletes it.

## 0.1.6

- Servers & chains: the ping always shows the exit country, also when it is the same as the host's.
- Test all is no longer disabled while one row is being tested; a stuck test stops showing "testing" after
  25 seconds. A test gives up after 20 seconds instead of 30.

## 0.1.5

- Pages fade in when you switch between them.
- Servers & chains: untested servers show no ping instead of "— ms"; failures are less loud; chains show each
  hop's country (a grey dot when unknown) and an Amnezia-only chain its location; no more letter avatars;
  readable labels on the selected chain.
- Shadowsocks no longer gets a red "NONE" (it encrypts by itself).

## 0.1.4

- New Material 3 look, the same as the Android app: teal colours (light and dark follow the system), a navigation
  rail, rounded blocks instead of cards and tables.
- Connect: the status, Switch and Start/Stop are at the bottom; click the status to check the exit (country and IP).
  Hops show protocol, security and port, and the country of their address.
- Servers & chains: chains first, then one block per host with its servers; Test all, Share all, New chain and Add
  at the bottom right.
- Routing: "Where does it go?" on top, rules with their conditions and a coloured Proxy / Direct / Block label.

## 0.1.3

- "Share all" on the Servers & chains page: every server and chain in one text, for sockmnezia on another
  computer or phone (already saved ones are not duplicated).
- Windows: the system proxy is now set the way Windows' own Settings, Edge and Chrome read it (it is shown in
  Settings → Network → Proxy); before, only older registry values were written, which many apps ignored.
- The app and tray icons are the sock from the Android app.
- Settings → Local proxy and App no longer flicker every second.
- Security: updated two libraries Xray uses with known vulnerabilities (zstd decompression could crash on bad
  data; WebSocket mask keys from a weak random source).

## 0.1.2

- Statistics: point at a day on the chart to see its exact numbers.

## 0.1.1

- New Statistics page: traffic per day (today, 7 or 30 days), sent and received, through each chain or server
  and directly (routing rules), also in TUN mode. Kept on this computer for a year; can be reset.

## 0.1.0

First desktop version (Windows 10/11, Linux with GTK 4), the same core as the Android app.

- Connect: the active chain left to right (this PC → hops → internet), Start/Stop, exit address and ping on
  click, live download/upload graphs, the local SOCKS5/HTTP address with copy.
- TUN mode: all traffic of the computer through the chain, also from apps without proxy settings; DNS over
  HTTPS through the chain, the local network keeps working. Choosing TUN installs a small system service
  (one administrator prompt; choosing another mode removes it), which keeps TUN up when sockmnezia is closed
  and starts with the computer. Nothing goes around the chain: when the proxy is stopped, internet traffic is
  blocked until you start it again or choose another mode.
- System proxy: Windows / GNOME / KDE settings point at a loopback port and stay so while the mode is chosen,
  also when the proxy is stopped or sockmnezia is closed: traffic then fails instead of going direct. Choosing
  Off puts the previous settings back.
- Servers & chains: grids with host groups, colour tags, ping and exit country; sort by name or ping, filter;
  Test / Test all without switching; double-click to connect. Server editor with fields or link/JSON; chain
  editor with drag-and-drop hops.
- Import with a preview from Ctrl+V anywhere, the Add menu or pasted text; share servers and chains as links,
  Xray JSON or a QR code.
- Tray: start/stop, switch chain or server (recent first), system proxy mode, copy the SOCKS address.
  Closing the window can keep sockmnezia in the tray; start with the system; start the proxy on launch.
- Amnezia subscription setup (key, gateway key from the official APK, CAPTCHA, location with ping), routing
  rules with presets and a route tester, geo files, log, update check.
- Saved keys and passwords are encrypted for your account (Windows DPAPI, the Linux keyring).
