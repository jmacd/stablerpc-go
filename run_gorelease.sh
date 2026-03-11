#!/usr/bin/env bash
#
# Exhaustive gorelease comparison of grpc-go v1.x tags.
#
# For each consecutive pair of semver tags (v1.15.0 → v1.15.1, v1.15.1 → v1.16.0, …),
# checks out the "new" tag and runs gorelease -base=<old> -version=<new>.
#
# Outputs:
#   results/              — one file per comparison with full gorelease output
#   results/summary.csv   — tag pair, exit code, incompatible change count
#
# Usage:
#   ./run_gorelease.sh                  # run all pairs
#   ./run_gorelease.sh v1.40.0 v1.50.0  # run only tags in [v1.40.0, v1.50.0]
#
set -euo pipefail

REPO_DIR="$(cd "$(dirname "$0")/grpc-go" && pwd)"
RESULTS_DIR="$(cd "$(dirname "$0")" && pwd)/results"
GORELEASE="$HOME/go/bin/gorelease"
GO125="$HOME/sdk/go1.25.7"

export GOROOT="$GO125"
export PATH="$GO125/bin:$PATH"

mkdir -p "$RESULTS_DIR"

# Collect all v1.x.y release tags (no pre-release suffixes like -dev, -GA)
mapfile -t ALL_TAGS < <(
  cd "$REPO_DIR" &&
  git tag | grep -E '^v1\.[0-9]+\.[0-9]+$' | sort -V
)

echo "Found ${#ALL_TAGS[@]} release tags total"

# Optional range filtering
RANGE_START="${1:-}"
RANGE_END="${2:-}"

tags=()
in_range=false
for t in "${ALL_TAGS[@]}"; do
  if [[ -z "$RANGE_START" ]]; then
    in_range=true
  elif [[ "$t" == "$RANGE_START" ]]; then
    in_range=true
  fi
  if $in_range; then
    tags+=("$t")
  fi
  if [[ -n "$RANGE_END" && "$t" == "$RANGE_END" ]]; then
    break
  fi
done

# We need go.mod to exist; it was introduced at v1.15.0.
# Filter out any tags before v1.15.0.
filtered=()
for t in "${tags[@]}"; do
  if cd "$REPO_DIR" && git show "$t:go.mod" &>/dev/null; then
    filtered+=("$t")
  fi
done
tags=("${filtered[@]}")

echo "Comparing ${#tags[@]} tags (from ${tags[0]} to ${tags[-1]})"
echo ""

SUMMARY="$RESULTS_DIR/summary.csv"
echo "base,version,exit_code,incompatible_count,compatible_count" > "$SUMMARY"

total=$((${#tags[@]} - 1))
i=0

for idx in $(seq 0 $((${#tags[@]} - 2))); do
  base="${tags[$idx]}"
  version="${tags[$idx+1]}"
  i=$((i + 1))
  label="${base}_to_${version}"

  echo "[$i/$total] $base → $version"

  outfile="$RESULTS_DIR/${label}.txt"

  cd "$REPO_DIR"
  git checkout "$version" --quiet 2>/dev/null

  set +e
  output=$("$GORELEASE" -base="$base" -version="$version" 2>&1)
  exit_code=$?
  set -e

  echo "$output" > "$outfile"

  # Count incompatible/compatible lines
  incompat=$(echo "$output" | grep -c '^## incompatible changes' || true)
  compat=$(echo "$output" | grep -c '^## compatible changes' || true)

  echo "$base,$version,$exit_code,$incompat,$compat" >> "$SUMMARY"

  if [[ $exit_code -ne 0 ]]; then
    echo "  ⚠ EXIT $exit_code — $incompat package(s) with incompatible changes"
  else
    echo "  ✓ compatible"
  fi
done

echo ""
echo "Done. Results in $RESULTS_DIR/"
echo "Summary: $SUMMARY"

# Print a quick recap
echo ""
echo "=== INCOMPATIBLE RELEASES ==="
awk -F, 'NR>1 && $3!=0 { printf "  %s → %s  (exit %s, %s pkg-sections with incompat)\n", $1, $2, $3, $4 }' "$SUMMARY"

breaking=$(awk -F, 'NR>1 && $3!=0' "$SUMMARY" | wc -l)
total_pairs=$(awk -F, 'NR>1' "$SUMMARY" | wc -l)
echo ""
echo "$breaking / $total_pairs version bumps had incompatible API changes."
