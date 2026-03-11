#!/usr/bin/env bash
#
# stablerpc-replay: Orchestrate a full stabilization pass across all grpc-go tags.
#
# This script iterates through every consecutive grpc-go tag pair and runs
# stablerpc-advance for each. It collects all artifacts and produces a
# pass-level summary.
#
# Usage:
#   ./cmd/stablerpc-replay.sh [start-tag] [end-tag]
#
# Examples:
#   ./cmd/stablerpc-replay.sh                    # all tags
#   ./cmd/stablerpc-replay.sh v1.15.0 v1.20.0    # range
#   ./cmd/stablerpc-replay.sh v1.15.0             # from v1.15.0 to latest
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
GRPC_DIR="$PROJECT_DIR/grpc-go"
STABLERPC_DIR="$PROJECT_DIR/stablerpc-go"

START_TAG="${1:-}"
END_TAG="${2:-}"

echo "=== stablerpc-replay ==="
echo ""

# --- Collect tags ---
mapfile -t ALL_TAGS < <(
  cd "$GRPC_DIR" &&
  git tag | grep -E '^v1\.[0-9]+\.[0-9]+$' | sort -V
)
echo "Found ${#ALL_TAGS[@]} release tags total"

# --- Filter by range ---
tags=()
in_range=false
for t in "${ALL_TAGS[@]}"; do
  if [ -z "$START_TAG" ]; then
    in_range=true
  elif [ "$t" = "$START_TAG" ]; then
    in_range=true
  fi
  if $in_range; then
    tags+=("$t")
  fi
  if [ -n "$END_TAG" ] && [ "$t" = "$END_TAG" ]; then
    break
  fi
done

echo "Replaying ${#tags[@]} tags (from ${tags[0]} to ${tags[-1]})"
echo ""

# --- Phase 1: Initialize from first tag ---
FIRST_TAG="${tags[0]}"
echo "=== Phase 1: Initialize from $FIRST_TAG ==="
"$SCRIPT_DIR/stablerpc-init.sh" "$FIRST_TAG" "$STABLERPC_DIR"
echo ""

# --- Phase 2: Advance through each consecutive pair ---
PASS_DIR="$PROJECT_DIR/pass_$(date -u +%Y%m%d_%H%M%S)"
mkdir -p "$PASS_DIR"

SUMMARY_CSV="$PASS_DIR/summary.csv"
echo "grpc_prev,grpc_new,tier1_changes,tier2_changes,oracle_needed,status" > "$SUMMARY_CSV"

total=$((${#tags[@]} - 1))
oracle_count=0
mechanical_count=0
error_count=0

for idx in $(seq 0 $((${#tags[@]} - 2))); do
  prev="${tags[$idx]}"
  new="${tags[$idx+1]}"
  step=$((idx + 1))

  echo ""
  echo "=== [$step/$total] $prev → $new ==="

  # Run stablerpc-advance
  ADVANCE_OUTPUT=$("$SCRIPT_DIR/stablerpc-advance.sh" "$prev" "$new" "$STABLERPC_DIR" 2>&1) || true

  # Classify the result
  if echo "$ADVANCE_OUTPUT" | grep -q "oracle review required"; then
    echo "  → ORACLE NEEDED"
    oracle_count=$((oracle_count + 1))
    STATUS="oracle_needed"
  elif echo "$ADVANCE_OUTPUT" | grep -q "applying mechanically"; then
    echo "  → Mechanical"
    mechanical_count=$((mechanical_count + 1))
    STATUS="mechanical"
  else
    echo "  → Error or unknown"
    error_count=$((error_count + 1))
    STATUS="error"
  fi

  # Count tier changes from the output
  t1=$(echo "$ADVANCE_OUTPUT" | grep "Tier 1.*changes:" | grep -oP '\d+' | head -1 || echo "0")
  t2=$(echo "$ADVANCE_OUTPUT" | grep "Tier 2.*changes:" | grep -oP '\d+' | head -1 || echo "0")

  echo "$prev,$new,$t1,$t2,$([ "$STATUS" = "oracle_needed" ] && echo "yes" || echo "no"),$STATUS" >> "$SUMMARY_CSV"

  # Save advance output
  echo "$ADVANCE_OUTPUT" > "$PASS_DIR/${prev}_to_${new}.log"
done

echo ""
echo "============================================="
echo "=== Replay Complete ==="
echo "============================================="
echo ""
echo "Results: $PASS_DIR/"
echo "Summary: $SUMMARY_CSV"
echo ""
echo "Total transitions:  $total"
echo "Mechanical:         $mechanical_count"
echo "Oracle needed:      $oracle_count"
echo "Errors:             $error_count"
echo ""

if [ "$oracle_count" -gt 0 ]; then
  echo "=== Versions requiring oracle review ==="
  grep "oracle_needed" "$SUMMARY_CSV" | awk -F, '{printf "  %s → %s (Tier 1 changes: %s)\n", $1, $2, $3}'
fi

echo ""
echo "Next steps:"
echo "  1. Review oracle-needed versions in $PASS_DIR/"
echo "  2. Apply stability techniques from PLAYBOOK.md"
echo "  3. Re-run replay to verify (pass N+1)"
