# Changelog

Each `## <version>` section becomes the GitHub release notes for that tag (tool/changelog.sh) and is
shown in the app's update card. Write for people using the app, not for developers.

## 1.1.23

- Checking a server now also tells apart a server that connects but stops sending data after the first few
  kilobytes (a common way connections get throttled): its pill shows "stalls" in amber instead of a time, and a
  long press explains it. Such a server passes a quick check but pages and downloads hang on it.

## 1.1.22

- Servers is now its own tab. Tapping a server, chain or group no longer switches to it: use "Make current" in its
  ⋮ menu (which also has Check, Share, Edit and Delete), so a stray tap while scrolling never changes what you use.
- The Switch button next to Start is gone, and so are the "Use this chain" / "Use this group" buttons in the editors.
- Rows in the server list no longer react to swipes (swipe to check or delete): use Check and Delete in the ⋮ menu.

## 1.1.21

- The "Amnezia subscription" screen is called "Amnezia" (not to be confused with Xray subscriptions).
- Countries of servers with a domain name: a name that couldn't be looked up is tried again when the proxy starts.

## 1.1.20

- Group order: touch and hold a server, then drag it. A plain swipe over the list scrolls again instead of moving
  servers.
- Updated a library used inside Xray (security fixes; the app does not use the affected feature).

## 1.1.19

- New group mode "First live one": traffic goes through the first server in your order that answers, and moves
  back up as soon as a higher one answers again. Drag servers to set the order.
- Picking servers for a group uses the same list as the server picker: grouped by host, with checkboxes and
  the number picked on each host.
- Servers with a domain name show their country too (the name is looked up through the system DNS).
- Hosts open and close faster.

## 1.1.18

- Group checks work while the proxy is stopped (they always failed then); a group check tries every server and
  shows the fastest that answers.
- While a group runs, its hop on Home shows the server in use and how many answer; the notification names it too.
- Notification title: spaces around the arrows.

## 1.1.17

- Servers list: tighter rows, and each host folds into one line (tap it to show its servers); the host of the
  server in use is marked with a check.
- Server groups connect reliably: a member is no longer taken out by one slow check (three checks per round, 10 s
  each), and starting waits until a member answers instead of blocking the first requests.
- Group editor: each server shows its last check (country and ping); tap it to check again.
- Check is also in the ⋮ menu of chains, groups and servers.

## 1.1.16

- Ping pills: tap one to test that chain, group or server (also on Home); long-press it to see the exit IP.

## 1.1.15

- Server groups: put 2–8 of your servers in a group and use it like one server, on its own or as a hop in a
  chain. The app checks the servers every few minutes and sends traffic through a live one (the fastest, or any
  live one). If a server goes down, traffic moves to another by itself; if none answers, traffic stops (nothing
  goes around the group). New group: Add → New group in the server list.
- Importing a full Xray config that balances between several servers (observatory + balancers) creates a group
  of them instead of keeping only the first server.
- A server that is in a group can't be deleted until it is taken out of the group.

## 1.1.14

- After you check the connection, Home warns when sites see the same address you connect to: apps that report
  your IP can get that server blocked. Use a chain whose last server is a different one.
- Test all and single tests no longer hit one server with several connections at once (a burst of TLS
  handshakes can make DPI freeze a server for minutes): one test per server at a time, in a mixed order.
- VLESS + Reality over plain TCP gets an amber "TCP" label (often throttled); tap it for why.
- VPN settings: a warning when only some apps use the VPN, and a new option to close the proxy ports while the
  VPN runs, so apps scanning the phone don't find them.

## 1.1.13

- Server list: tapping a failed ping tests again right away, without the error message first.

## 1.1.12

- Stats: a session log. Each run of the proxy with its start and end time, how long it ran, the chain or
  server and its hops (names as they were then), proxy or VPN, and traffic. Kept on the phone only, for 90 days;
  "Clear" deletes it. A run that ended because Android closed the app is marked, with an approximate end.
- Home: Received comes before Sent, as on the Stats tab.

## 1.1.11

- Server list: the ping always shows the exit country, also when it is the same as the host's.
- Server list: a test that fails or hangs no longer leaves the row stuck on "testing", and Test all always
  works (it shows a spinner while it runs). Tapping a failed ping explains the error, with "Test" to try again.
  A test gives up after 20 seconds instead of 30.
- Home: a single server shows without a hop number.

## 1.1.10

- Smooth transitions: screens slide and fade instead of popping in, and no longer jump for a frame when they
  open; the status and blocks on Home fade in and out.
- Screens show their content right away instead of starting empty.
- Home: Switch and Start/Stop sit above a full-width status, so the exit IP is no longer cut off; a single
  server shows as its one hop, without a separate title; hop names are no longer broken mid-word.
- Server list: names get the whole line, with the pills and ping under them; buttons hide while you scroll down;
  untested servers show no ping instead of "— ms"; failures are less loud; unknown countries show as a grey dot.
- Shadowsocks no longer gets a red "none" (it encrypts by itself); readable pills on the selected row and in the
  dark theme; Stats and Routing tabs have fitting icons.

## 1.1.9

- New Material 3 look: teal colours in light and dark, rounded blocks instead of cards. On Android 12+ you can
  switch to colours from your wallpaper in Settings.
- Home: no big title; the status, Switch and Start/Stop sit together at the bottom right, under your thumb. Tap
  the status to check the exit IP and its country.
- The Proxy/VPN choice moved to Settings ("How apps use it").
- Servers: chains first, then one block per host with its servers. Every server and hop shows its protocol,
  security and port, and pings come with the country.
- Routing: "Where does it go?" on top; rules show their conditions and a coloured Proxy / Direct / Block label.

## 1.1.8

- "Share all" (under the server list): every server and chain in one text. Import it into sockmnezia on another
  phone or computer to get them all; chains and servers you already have are not duplicated.
- Security: updated two libraries Xray uses with known vulnerabilities (zstd decompression could crash on bad
  data; WebSocket mask keys from a weak random source).

## 1.1.7

- Stats: tap or drag on the chart to see a day's exact numbers; long chain and server names are no longer
  cut off, and the legend no longer breaks in the middle of a value.

## 1.1.6

- New Stats tab: traffic per day (today, 7 or 30 days), sent and received, through each chain or server and
  directly (routing rules). Counted on the phone while the proxy runs, kept for a year; can be reset.
- Uses less battery: the notification's speed line is only updated while the screen is on.
- Settings → VPN mode shows whether Android protects you while the VPN is down (Always-on VPN and "Block
  connections without VPN") and opens Android's VPN settings to turn it on. Nothing is changed for you.

## 1.1.5

- Chain editor: a chain left unnamed now keeps its name in step with its hops (renames and hop changes), and
  the empty name field shows that name as a hint.
- Chain editor: reorder hops by dragging the ≡ handle (up/down buttons are gone; screen readers get move
  actions instead).
- Chain editor: server tags wrap onto a second line instead of cutting off the port; Share and Delete sit on
  their own row so "Save" no longer wraps.

## 1.1.4

- "Test all" first clears every remembered ping, so old results never sit next to new ones.

## 1.1.3

- Chain editor: "Add hop" opens the same server list as Switch (host groups, tags, ping, Test all, sort,
  swipe), with Amnezia at the top; tapping a server adds it as a hop. Unsaved edits to the chain are kept
  while you pick.

## 1.1.2

- Server list: servers are grouped by host (with the country of an IP host), and each shows small coloured
  tags for its protocol, security (no encryption stands out in red), transport and port.
- Every chain and server shows its last test as a small ping pill (green, amber or red, "failed", or untested)
  that runs a test when tapped; results are kept. "Test all" tests everything a few at a time, and the list
  sorts by name or by ping.
- Swipe a row right to test it, left to delete it (asks first).
- The same tags in the chain editor, the "Add hop" list and the chain on the Home screen.

## 1.1.1

- In-app updates: when a newer release is available, "Update" downloads the APK for this phone, checks it
  against the release's checksums and installs it (Android asks you to confirm; the first time, allow
  sockmnezia to install apps). The proxy or VPN starts again after the update if it was running.
- Chain editor: the "Add hop" list scrolls when you have many servers.
- Home screen: the connection-check block is at least four lines tall.

## 1.1.0

- VPN mode: switch Home between Proxy and VPN. In VPN mode the whole phone (or the apps you choose) goes
  through the selected chain or server, also apps without proxy settings. The proxy ports keep working
  beside it. Android's Always-on VPN is supported, and a broken hop blocks traffic instead of letting it
  around the chain.
- Settings → VPN mode: DNS (public resolvers through the chain, DNS-over-HTTPS in the app, or your own
  servers), local network (bypasses the VPN, or blocked), and apps (all, only chosen, all except chosen,
  with an app list and search).
- Home screen: the connection-check block is always at least three lines tall, so it is easy to tap.
- Home screen: the Background work card only shows while a setting needs changing (battery optimization,
  background restriction, notifications, data saver, pausing unused apps). Advice such as the phone-maker
  note or unexpected stops stays on the Background work screen.

## 1.0.4

- "Switch" opens a full screen instead of a sheet: chains and single servers, each with Test and a ⋮ menu.
  Server rows no longer list the chains they are used in.
- Server editor: add or edit a server field by field (protocol, address, port, credentials, transport,
  TLS/Reality and their settings) or as a link / Xray JSON, and switch between the two. Editing keeps the
  server in the chains that use it, and an edit that would break one of them is refused. "Import links"
  next to "Add server" takes several links or a shared chain.

## 1.0.3

- Home screen: Switch and start/stop are now two same-size round icon buttons side by side, where start/stop
  used to be (start/stop on the right).

## 1.0.2

- The button above start/stop now reads "Switch" with a left-right arrows icon.
- Sheets (chain/server switcher, sharing, adding a hop) open fully instead of half-way.

## 1.0.1

- One sheet to choose what to connect through, opened from the Home card or the new button above
  start/stop: saved chains and, in a separate list, single servers. A single server can be used directly, no
  one-hop chain needed. Each row has Test (exit address and ping through it, without switching or touching
  the running proxy) and a ⋮ menu: edit or rename, share, delete (with confirmation). "New chain" and "Add
  server" are in the same sheet, so the Servers tab is gone.
- Routing → Geo files: updating shows progress (which file, downloaded of total size, then verifying),
  also when the weekly update runs while the app is open. Only one update runs at a time.

## 1.0.0

Multihop: sockmnezia is now a chain builder. Amnezia is one possible hop, alongside your own servers.

- Chains replace the three modes: build a chain of hops (Amnezia and your own servers, in any order, up to
  5), save several and switch between them on the Home screen. Each hop is reached through the one before
  it; the last one is the exit. Your current mode and server are converted into chains automatically.
- Servers tab: servers are no longer "selected"; each shows the chains it is used in, and a server that a
  chain uses cannot be deleted until it is removed from that chain.
- Settings: "Reach the Amnezia gateway through" picks a server (or direct). When the chain has hops before
  Amnezia, the gateway request always goes through them.
- Share a saved server (link, QR code) or a whole chain (links or Xray JSON). Amnezia is shared as a
  placeholder: whoever imports the chain uses their own subscription. "Add server" also accepts several links
  or a shared chain, shows what will be imported, and reuses servers you already have.
- Fixed: "Find fastest" while connected could leave the running proxy broken until it was restarted.
- Home screen: the connection-check block is more compact (state and ping on one line, the full route below,
  wrapped instead of cut) and the start/stop button overlaps its corner.
- The exit address and ping are cleared when you switch server, location or settings, and a failed check
  shows "check failed" instead of the previous result.
- The notification title lists the hops of the active chain.

## 0.5.1

- Home screen: the start/stop button no longer gets cropped where it overlaps the connection-check block.
- Notification: title and subtitle are swapped (title now shows the exit country or your own server name
  instead of a generic mode label), and shows download speed first, then upload.

## 0.5.0

- Home screen: a "Find fastest" button opens a dialog that pings every available location (up to 3 tries
  each) and lists them sorted by the lowest ping found.
- Snackbars can now be dismissed.
- Home screen: the start/stop button now floats half over the connection-check block instead of sitting
  fully inside it.

## 0.4.0

- Premium country picker is now sorted alphabetically.
- Route hops and the exit address show a country hint (e.g. `[US]`) when the geo database is available.
- Disabled the predictive back gesture.
- Home screen: the start/stop button is now above the connection status, route and exit address.

## 0.3.1

- Long-pressing the Quick Settings tile opens the app.
- No fade animation when switching tabs.
- Notification shows upload speed first, then download.
- Settings: the last block is now tiles.
- Update check now finds the latest GitHub releases.
- Sharper, centred app icon and a tidier notification icon.

## 0.3.0

- Home screen: modes as a list with the own server picker inside; a bottom bar with connection state, the full route (every server address), exit address, ping and the start/stop button.
- Quick Settings tile and launcher shortcut to toggle the proxy.
- Notification shows live speed and total traffic, without time, addresses or ports.
- Amnezia screen shows the device ID listed in Amnezia's device list; the socks5:// link is copied from Settings.

## 0.1.0

- First version: a local SOCKS5/HTTP proxy for Android that runs your Amnezia Premium subscription's VLESS config, optionally exiting through your own server.
- Password-protected proxy on a random port (both editable), UDP off by default, private addresses always blocked.
- Routing rules with geosite/geoip, presets and a rule tester; background health checks; update check.
