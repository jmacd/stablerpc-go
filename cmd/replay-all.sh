#!/bin/bash
# replay-all.sh — Clean-room replay of stablerpc-go from scratch.
#
# Expects stablerpc-go/ to be a clone of github.com/jmacd/stablerpc-go.
# Resets to origin/main (single initial commit), creates a replay branch,
# and builds the full version history.
#
# Usage: ./cmd/replay-all.sh [start_tag] [end_tag]
#   Default: v1.0.5 through latest

set -euo pipefail

BASE=/home/jmacdonald/src/otel/go-play
STABLERPC="$BASE/stablerpc-go"
GRPC="$BASE/grpc-go"
STEP="$BASE/cmd/stablerpc-step.sh"
RESULTS="$BASE/results/gorelease"
MODULE_PATH="github.com/jmacd/stablerpc-go"

export PATH=~/go/bin:~/sdk/go1.25.7/bin:$PATH

# Collect all v1.x.y tags from grpc-go, sorted semver
mapfile -t ALL_TAGS < <(
  cd "$GRPC" && git tag | grep -E '^v1\.[0-9]+\.[0-9]+$' | sort -V
)

# Filter to range
START_TAG="${1:-v1.0.5}"
END_TAG="${2:-${ALL_TAGS[-1]}}"

tags=()
in_range=false
for t in "${ALL_TAGS[@]}"; do
  [[ "$t" == "$START_TAG" ]] && in_range=true
  $in_range && tags+=("$t")
  [[ "$t" == "$END_TAG" ]] && break
done

echo "Replaying ${#tags[@]} versions: ${tags[0]} → ${tags[-1]}"
echo ""

# Reset stablerpc-go to origin/main and create a fresh replay branch
cd "$STABLERPC"
git fetch origin --quiet
# Delete all local tags (replay will recreate them)
git tag -l | xargs -r git tag -d >/dev/null 2>&1 || true
# Reset to the single initial commit on main
git checkout --quiet main
git reset --hard origin/main --quiet
# Create or reset the replay branch
BRANCH="replay/$(date +%Y%m%d)"
git branch -D "$BRANCH" 2>/dev/null || true
git checkout -b "$BRANCH" --quiet
echo "Branch: $BRANCH (from origin/main)"

# Ensure results dir
mkdir -p "$RESULTS"

# Bootstrap first version (no proxy or gorelease needed)
FIRST="${tags[0]}"
echo "=========================================="
echo "BOOTSTRAP: $FIRST"
echo "=========================================="
bash "$STEP" --bootstrap "$FIRST"
echo ""

# Loop through remaining pairs
FAIL_COUNT=0
TOTAL=$((${#tags[@]} - 1))

for idx in $(seq 1 $((${#tags[@]} - 1))); do
  PREV="${tags[$idx-1]}"
  NEXT="${tags[$idx]}"
  echo ""
  echo "=========================================="
  echo "[$idx/$TOTAL] $PREV → $NEXT"
  echo "=========================================="

  if ! bash "$STEP" "$PREV" "$NEXT"; then
    echo "❌ FAILED: $PREV → $NEXT"
    FAIL_COUNT=$((FAIL_COUNT + 1))
  fi
done

# Summary
echo ""
echo "=========================================="
echo "REPLAY COMPLETE"
echo "=========================================="
echo "Versions: ${#tags[@]} (${tags[0]} → ${tags[-1]})"
echo "Transitions: $TOTAL"
echo "Failures: $FAIL_COUNT"
echo ""

cd "$STABLERPC"
echo "Tags: $(git tag | wc -l)"
echo "Commits: $(git log --oneline | wc -l)"

# Count root-package incompatible changes
if ls "$RESULTS"/stablerpc_*.txt >/dev/null 2>&1; then
  INCOMPAT=0
  ESCAPED_PATH=$(echo "$MODULE_PATH" | sed 's/[.\/]/\\&/g')
  for f in "$RESULTS"/stablerpc_*.txt; do
    ROOT=$(sed -n "/^# ${ESCAPED_PATH}$/,/^# ${ESCAPED_PATH}\//{ /^## incompatible/,/^## compatible\|^$/p }" "$f" | grep -v '^##' | grep -v '^$' || true)
    if [ -n "$ROOT" ]; then
      INCOMPAT=$((INCOMPAT + 1))
      echo "  ⚠️  $(basename $f .txt)"
    fi
  done
  echo ""
  echo "Root-package incompatible transitions: $INCOMPAT / $TOTAL"
fi
