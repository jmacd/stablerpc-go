#!/bin/bash
# run-replay.sh — Launch a replay as a background process with logging.
#
# Usage:
#   bash cmd/run-replay.sh [start_tag] [end_tag]
#   bash cmd/run-replay.sh                       # full replay (v1.0.5 → latest)
#   bash cmd/run-replay.sh v1.0.5 v1.34.0        # spot range
#
# The replay runs in the background. Monitor with:
#   tail -f /tmp/replay-latest.log
#   bash cmd/check-results.sh results/gorelease/latest
#
# The log file path is printed on launch.

set -euo pipefail

BASE="$(cd "$(dirname "$0")/.." && pwd)"
TIMESTAMP=$(date +%Y%m%d-%H%M%S)
LOGFILE="/tmp/replay-${TIMESTAMP}.log"
LATEST_LOG="/tmp/replay-latest.log"

echo "=== stablerpc-go replay ==="
echo "Range: ${1:-v1.0.5} → ${2:-latest}"
echo "Log:   $LOGFILE"
echo ""

# Clean and launch in background
(
  cd "$BASE"
  bash cmd/clean-replay.sh
  bash cmd/replay-all.sh "$@"
) > "$LOGFILE" 2>&1 &

PID=$!
ln -sf "$LOGFILE" "$LATEST_LOG"

echo "Started: PID $PID"
echo ""
echo "Monitor:"
echo "  tail -f $LATEST_LOG"
echo "  bash cmd/check-results.sh results/gorelease/latest"
echo ""
echo "Stop:"
echo "  kill $PID"
