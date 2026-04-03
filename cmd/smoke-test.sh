#!/bin/bash
# smoke-test.sh — Run gorelease on a small set of critical transitions.
#
# Tests ~10 transitions that cover the most common failure patterns,
# providing fast feedback (minutes) before launching a full replay.
#
# Usage: ./cmd/smoke-test.sh
# Prereq: output/ repo must exist with tagged versions.

set -euo pipefail

BASE="$(cd "$(dirname "$0")/.." && pwd)"
STABLERPC="$BASE/output"
RESULTS="$BASE/results/gorelease"

export PATH=~/go/bin:~/sdk/go1.25.7/bin:$PATH

# Critical transitions covering major failure patterns:
#   - ServiceConfig introduction, LBPolicy type change
#   - ChannelzMetric package move
#   - Bridge activation boundary
#   - Mass symbol removal (balancer, naming)
#   - MethodConfig type identity
#   - WithChannelzParentID signature
#   - Interface method additions
#   - SharedBufferPool removal
#   - Near-latest (modern)
TRANSITIONS=(
  "v1.0.5:v1.2.0"
  "v1.7.5:v1.8.0"
  "v1.12.2:v1.13.0"
  "v1.19.1:v1.20.0"
  "v1.29.1:v1.30.0"
  "v1.33.3:v1.34.0"
  "v1.45.0:v1.46.0"
  "v1.57.2:v1.58.0"
  "v1.65.1:v1.66.0"
  "v1.78.0:v1.79.0"
)

if [ ! -d "$STABLERPC/.git" ]; then
  echo "ERROR: output/ repo does not exist. Run replay-all.sh first."
  exit 1
fi

echo "Smoke-testing ${#TRANSITIONS[@]} critical transitions..."
echo ""

pass=0
fail=0
skip=0

for pair in "${TRANSITIONS[@]}"; do
  base="${pair%%:*}"
  release="${pair##*:}"
  result_file="$RESULTS/stablerpc_${base}_${release}.txt"

  if [ ! -f "$result_file" ]; then
    echo "  SKIP $base → $release (no result file)"
    skip=$((skip + 1))
    continue
  fi

  # Check for analysis failures (gorelease couldn't run)
  if head -3 "$result_file" | grep -q "cannot find module\|invalid version\|errors loading module"; then
    echo "  ❌ FAIL $base → $release (analysis failure)"
    head -3 "$result_file" | sed 's/^/       /'
    fail=$((fail + 1))
    continue
  fi

  # Check for root-package incompatible changes
  root_incompat=$(awk '/^# go\.stablerpc\.io\/grpc$/{found=1; next} /^# go\.stablerpc\.io\/grpc\//{found=0} /^# summary/{found=0} found && /^## incompatible/{ic=1; next} found && ic && /^##/{ic=0} found && ic && /^[A-Z(*]/' "$result_file" | wc -l)

  if [ "$root_incompat" -gt 0 ]; then
    echo "  ⚠️  WARN $base → $release ($root_incompat root incompatible)"
    fail=$((fail + 1))
  else
    echo "  ✅ PASS $base → $release"
    pass=$((pass + 1))
  fi
done

echo ""
echo "Results: $pass pass, $fail fail/warn, $skip skip"
echo ""

if [ "$fail" -gt 0 ]; then
  echo "⚠️  Some smoke tests failed — review before full replay"
  exit 1
else
  echo "✅ All smoke tests passed"
  exit 0
fi
