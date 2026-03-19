#!/bin/bash
# clean-replay.sh — Clean all replay state for a fresh run.
#
# Removes:
#   output/          — synthesized stablerpc-go repo
#   /tmp/stablerpc-replay/  — isolated GOMODCACHE and GOPROXY
#   results/gorelease/      — gorelease output files
#
# Safe to run at any time. Does not touch your real ~/go module cache.

set -euo pipefail

BASE="$(cd "$(dirname "$0")/.." && pwd)"

echo "Cleaning replay state..."

rm -rf "$BASE/output"
echo "  removed output/"

# Clean only our module paths from the modcache, preserving third-party deps.
# This avoids re-downloading cloud.google.com, protobuf, etc. on every run.
MODCACHE="/tmp/stablerpc-replay/modcache"
if [ -d "$MODCACHE" ]; then
    chmod -R u+w "$MODCACHE/go.stablerpc.io" 2>/dev/null || true
    rm -rf "$MODCACHE/go.stablerpc.io" 2>/dev/null || true
    rm -rf "$MODCACHE/cache/download/go.stablerpc.io" 2>/dev/null || true
    rm -rf "$MODCACHE/cache/download/google.golang.org/grpc" 2>/dev/null || true
    echo "  cleaned stablerpc + grpc from modcache (third-party deps preserved)"
fi
# Clean proxy and GOPATH but keep modcache
rm -rf /tmp/stablerpc-replay/proxy 2>/dev/null || true
rm -rf /tmp/stablerpc-replay/gopath 2>/dev/null || true
rm -rf /tmp/stablerpc-replay/gocache 2>/dev/null || true
echo "  cleaned proxy/gopath/gocache"

rm -rf "$BASE/results/gorelease"
mkdir -p "$BASE/results/gorelease"
echo "  cleaned results/gorelease/"

echo "Done. Ready for: bash cmd/replay-all.sh"
