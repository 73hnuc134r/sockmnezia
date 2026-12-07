#!/usr/bin/env bash
# Builds the desktop app: the web UI, then the Go binary with it embedded.
#   tool/desktop-build.sh [GOOS/GOARCH] [output]   (default: this machine, desktop/build/bin/sockmnezia[.exe])
# Linux builds need cgo with GTK 4 and WebKitGTK 6 (Debian/Ubuntu: libgtk-4-dev libwebkitgtk-6.0-dev);
# Windows builds need no cgo and cross-compile from anywhere.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
target="${1:-$(go env GOOS)/$(go env GOARCH)}"
goos="${target%/*}" goarch="${target#*/}"
ext=""; [[ "$goos" == windows ]] && ext=".exe"
out="${2:-$root/desktop/build/bin/sockmnezia$ext}"
version="${VERSION:-$(bash "$root/tool/version.sh" desktop)}"

(cd "$root/desktop/frontend" && { [[ -d node_modules ]] || npm ci --no-audit --no-fund; } && npm run build)

ldflags="-s -w -checklinkname=0 -X main.Version=$version"
[[ "$goos" == windows ]] && ldflags+=" -H windowsgui"
cd "$root/desktop"
# production: Wails release mode (no developer tools, so no Inspect/Reload in the webview's context menu).
# Linux: C17, so glibc's headers don't turn atoi/strtol in Wails' C code into the C23 variants (glibc 2.38+); newer
# compilers default to C23. The binary must run on glibc 2.34 (RHEL 9 and clones, Fedora 35+, Debian 12; D52).
cflags="${CGO_CFLAGS:--O2 -g}"
[[ "$goos" == linux ]] && cflags+=" -std=gnu17"
GOOS=$goos GOARCH=$goarch CGO_CFLAGS="$cflags" go build -trimpath -tags production -ldflags "$ldflags" -o "$out" .
if [[ "$goos" == linux ]] && command -v objdump >/dev/null; then
  need=$(objdump -T "$out" | grep -oE 'GLIBC_2\.[0-9]+' | sort -uV | tail -1)
  if [[ "$(printf '%s\n' "$need" GLIBC_2.34 | sort -V | tail -1)" != GLIBC_2.34 ]]; then
    echo "error: $out needs $need, at most GLIBC_2.34 is allowed (D52):" >&2
    objdump -T "$out" | grep -F "($need)" >&2
    exit 1
  fi
fi
echo "$out ($version)"
