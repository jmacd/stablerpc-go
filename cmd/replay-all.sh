#!/bin/bash
# replay-all.sh — Clean-room replay of stablerpc-go from scratch.
#
# Creates a fresh git repo in output/, replays all grpc-go versions
# through stablerpc-step.sh, and validates with gorelease.
#
# Usage: ./cmd/replay-all.sh [start_tag] [end_tag]
#   Default: v1.0.5 through latest

set -euo pipefail

BASE="$(cd "$(dirname "$0")/.." && pwd)"
STABLERPC="$BASE/output"
GRPC="$BASE/grpc-go"
STEP="$BASE/cmd/stablerpc-step.sh"
RESULTS_BASE="$BASE/results/gorelease"
MODULE_PATH="go.stablerpc.io/grpc"

# Determine iteration number from existing directories
ITER_NUM=1
for d in "$RESULTS_BASE"/iter-*; do
  if [ -d "$d" ]; then
    n="${d##*iter-}"
    if [ "$n" -ge "$ITER_NUM" ]; then
      ITER_NUM=$((n + 1))
    fi
  fi
done

RESULTS="$RESULTS_BASE/iter-${ITER_NUM}"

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

# Fresh output directory
rm -rf "$STABLERPC"
mkdir -p "$STABLERPC"
cd "$STABLERPC"
git init --quiet
git commit --allow-empty -m "initial (empty)" --quiet
echo "Initialized fresh repo: $STABLERPC"

# Create per-iteration results directory (previous iterations are preserved)
mkdir -p "$RESULTS"

# Update 'latest' symlink so stablerpc-step.sh and check scripts find it
ln -sfn "iter-${ITER_NUM}" "$RESULTS_BASE/latest"

echo "Results: $RESULTS (iteration $ITER_NUM)"

# Mark replay as in-progress so mid-replay saves are visible
echo "Replay started: $(date -Iseconds)" > "$RESULTS/.in-progress"
echo "Range: ${tags[0]} → ${tags[-1]}"  >> "$RESULTS/.in-progress"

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

# Remove in-progress marker — results are now a complete set safe to commit
rm -f "$RESULTS/.in-progress"

cd "$STABLERPC"
echo "Tags: $(git tag -l | wc -l)"
echo "Commits: $(git --no-pager log --oneline | wc -l)"

# Validate result file count matches expected transitions
RESULT_COUNT=$(ls "$RESULTS"/stablerpc_*.txt 2>/dev/null | wc -l)
if [ "$RESULT_COUNT" -ne "$TOTAL" ]; then
  echo ""
  echo "⚠️  RESULT COUNT MISMATCH: expected $TOTAL, got $RESULT_COUNT"
  # Find missing transitions
  for idx in $(seq 1 $((${#tags[@]} - 1))); do
    PREV="${tags[$idx-1]}"
    NEXT="${tags[$idx]}"
    if [ ! -f "$RESULTS/stablerpc_${PREV}_${NEXT}.txt" ]; then
      echo "   MISSING: ${PREV} → ${NEXT}"
    fi
  done
fi

# Count root-package incompatible changes
if ls "$RESULTS"/stablerpc_*.txt >/dev/null 2>&1; then
  INCOMPAT=0
  SUBPKG_ERR_COUNT=0
  SUBPKG_INCOMPAT_COUNT=0
  GORELEASE_INVALID=0
  ESCAPED_PATH=$(echo "$MODULE_PATH" | sed 's/[.\/]/\\&/g')
  for f in "$RESULTS"/stablerpc_*.txt; do
    # Validate gorelease produced real analysis (contains module path headers or summary)
    if ! grep -q "^# ${ESCAPED_PATH}\|^# summary" "$f"; then
      GORELEASE_INVALID=$((GORELEASE_INVALID + 1))
      echo "  ❌ NO ANALYSIS: $(basename "$f" .txt)"
      continue
    fi
    ROOT=$(sed -n "/^# ${ESCAPED_PATH}$/,/^# ${ESCAPED_PATH}\//{ /^## incompatible/,/^## compatible\|^$/p }" "$f" | grep -v '^##' | grep -v '^$' || true)
    if [ -n "$ROOT" ]; then
      INCOMPAT=$((INCOMPAT + 1))
      echo "  ⚠️  ROOT INCOMPAT: $(basename "$f" .txt)"
    fi
    SERR=$(grep "^## errors" "$f" || true)
    if [ -n "$SERR" ]; then
      SUBPKG_ERR_COUNT=$((SUBPKG_ERR_COUNT + 1))
    fi
    SINC=$(sed -n "/^# ${ESCAPED_PATH}\//,/^# /{ /^## incompatible/,/^## compatible\|^# \|^$/p }" "$f" | grep -v '^##' | grep -v '^$' | grep -v '^#' || true)
    if [ -n "$SINC" ]; then
      SUBPKG_INCOMPAT_COUNT=$((SUBPKG_INCOMPAT_COUNT + 1))
      echo "  ⚠️  SUBPKG INCOMPAT: $(basename "$f" .txt)"
    fi
  done
  echo ""
  echo "Root-package incompatible transitions: $INCOMPAT / $TOTAL"
  echo "Subpackage build error transitions: $SUBPKG_ERR_COUNT / $TOTAL"
  echo "Subpackage incompatible transitions: $SUBPKG_INCOMPAT_COUNT / $TOTAL"
  if [ "$GORELEASE_INVALID" -gt 0 ]; then
    echo "Gorelease analysis failures: $GORELEASE_INVALID / $TOTAL"
  fi
fi

# Exit with error if anything went wrong
if [ "$FAIL_COUNT" -gt 0 ] || [ "${GORELEASE_INVALID:-0}" -gt 0 ] || [ "$RESULT_COUNT" -ne "$TOTAL" ]; then
  echo ""
  echo "❌ REPLAY HAD ISSUES — review above for details"
  exit 1
fi
