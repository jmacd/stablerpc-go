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

chmod -R u+w /tmp/stablerpc-replay 2>/dev/null || true
rm -rf /tmp/stablerpc-replay
echo "  removed /tmp/stablerpc-replay/"

rm -rf "$BASE/results/gorelease"
mkdir -p "$BASE/results/gorelease"
echo "  cleaned results/gorelease/"

echo "Done. Ready for: bash cmd/replay-all.sh"
