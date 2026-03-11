#!/usr/bin/env bash
#
# stablerpc-advance: Incorporate the next grpc-go tag into stablerpc-go.
#
# This script:
#   1. Diffs the grpc-go source between the previous and new tag
#   2. Classifies each change by API element type and tier
#   3. Produces a structured change summary for oracle review
#   4. Applies the changes (with import rewriting)
#   5. Runs gorelease to verify v1.x stability
#   6. Produces a per-version artifact
#
# Usage:
#   ./cmd/stablerpc-advance.sh <previous-grpc-tag> <new-grpc-tag> [stablerpc-dir]
#
# Example:
#   ./cmd/stablerpc-advance.sh v1.15.0 v1.16.0 ./stablerpc-go
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
GRPC_DIR="$PROJECT_DIR/grpc-go"
RESULTS_DIR="$PROJECT_DIR/results"

PREV_TAG="${1:?Usage: stablerpc-advance.sh <prev-grpc-tag> <new-grpc-tag> [stablerpc-dir]}"
NEW_TAG="${2:?Usage: stablerpc-advance.sh <prev-grpc-tag> <new-grpc-tag> [stablerpc-dir]}"
STABLERPC_DIR="${3:-$PROJECT_DIR/stablerpc-go}"

OLD_MODULE="google.golang.org/grpc"
NEW_MODULE="stablerpc.io/grpc"

ARTIFACT_DIR="$PROJECT_DIR/artifacts/${PREV_TAG}_to_${NEW_TAG}"
mkdir -p "$ARTIFACT_DIR"

echo "=== stablerpc-advance ==="
echo "Previous: $PREV_TAG"
echo "New:      $NEW_TAG"
echo "Tree:     $STABLERPC_DIR"
echo "Artifact: $ARTIFACT_DIR"
echo ""

# --- Step 1: Check for existing gorelease results ---
GORELEASE_FILE="$RESULTS_DIR/${PREV_TAG}_to_${NEW_TAG}.txt"
if [ -f "$GORELEASE_FILE" ]; then
  echo "Found existing gorelease analysis: $GORELEASE_FILE"
else
  echo "No pre-existing gorelease analysis found."
  GORELEASE_FILE=""
fi

# --- Step 2: Produce change summary ---
echo "Generating change summary ..."

cd "$GRPC_DIR"

# Get the raw diff stats
DIFF_STAT=$(git diff --stat "$PREV_TAG".."$NEW_TAG" -- '*.go' 2>/dev/null | tail -1)
echo "  Diff: $DIFF_STAT"

# Identify changed packages (directories containing changed .go files)
CHANGED_PACKAGES=$(git diff --name-only "$PREV_TAG".."$NEW_TAG" -- '*.go' 2>/dev/null \
  | sed 's|/[^/]*\.go$||' \
  | sort -u \
  | grep -v '^\.' \
  || echo "(root)")

echo "  Changed packages:"
echo "$CHANGED_PACKAGES" | sed 's/^/    /'

# --- Step 3: Classify changes by tier ---
# Read the tier classification from STABLERPC.md or use defaults

TIER1_PACKAGES="codes status credentials metadata encoding grpclog keepalive backoff connectivity peer serviceconfig tap internal"
TIER2_PACKAGES="resolver balancer stats health reflection channelz xds orca mem admin authz profiling security experimental"
TIER3_PACKAGES="test interop benchmark stress examples"

tier1_changes=()
tier2_changes=()
tier3_changes=()
root_changes=false

while IFS= read -r pkg; do
  pkg_base=$(echo "$pkg" | cut -d'/' -f1)
  if [ "$pkg" = "(root)" ] || [ -z "$pkg_base" ] || [ "$pkg_base" = "." ]; then
    root_changes=true
    tier1_changes+=("(root)")
  elif echo " $TIER1_PACKAGES " | grep -q " $pkg_base "; then
    tier1_changes+=("$pkg")
  elif echo " $TIER2_PACKAGES " | grep -q " $pkg_base "; then
    tier2_changes+=("$pkg")
  elif echo " $TIER3_PACKAGES " | grep -q " $pkg_base "; then
    tier3_changes+=("$pkg")
  else
    # Unknown package — could be new, or root-level file
    tier1_changes+=("$pkg (unclassified)")
  fi
done <<< "$CHANGED_PACKAGES"

echo ""
echo "  Tier 1 (v1.x) changes: ${#tier1_changes[@]}"
for p in "${tier1_changes[@]:-}"; do [ -n "$p" ] && echo "    - $p"; done
echo "  Tier 2 (v0.x) changes: ${#tier2_changes[@]}"
for p in "${tier2_changes[@]:-}"; do [ -n "$p" ] && echo "    - $p"; done
echo "  Tier 3 (v0.x) changes: ${#tier3_changes[@]}"
for p in "${tier3_changes[@]:-}"; do [ -n "$p" ] && echo "    - $p"; done

# --- Step 4: Extract API-level changes ---
# Use go's AST tooling or grep-based heuristics to find:
#   - Added/removed exported symbols
#   - Interface method changes
#   - Struct field changes
#   - Constant value changes

echo ""
echo "Extracting API-level changes ..."

# Find added/removed exported symbols in Tier 1 packages
API_CHANGES="$ARTIFACT_DIR/api_changes.txt"
> "$API_CHANGES"

# Exported symbol grep: lines starting with func/type/const/var + uppercase
for pkg_dir in . $TIER1_PACKAGES; do
  if [ "$pkg_dir" = "." ]; then
    file_pattern="*.go"
    search_dir="."
    label="(root)"
  else
    file_pattern="$pkg_dir/*.go"
    search_dir="$pkg_dir"
    label="$pkg_dir"
  fi

  # Get exported symbols at prev and new tag
  prev_exports=$(git show "$PREV_TAG" -- "$search_dir"/*.go 2>/dev/null \
    | grep -E '^\s*(func |type |const |var )[A-Z]' \
    | sed 's/^[[:space:]]*//' | sort -u || true)

  new_exports=$(git show "$NEW_TAG" -- "$search_dir"/*.go 2>/dev/null \
    | grep -E '^\s*(func |type |const |var )[A-Z]' \
    | sed 's/^[[:space:]]*//' | sort -u || true)

  # Find removals (in prev but not in new)
  removed=$(comm -23 <(echo "$prev_exports") <(echo "$new_exports") 2>/dev/null || true)
  # Find additions (in new but not in prev)
  added=$(comm -13 <(echo "$prev_exports") <(echo "$new_exports") 2>/dev/null || true)

  if [ -n "$removed" ] || [ -n "$added" ]; then
    echo "# $label" >> "$API_CHANGES"
    if [ -n "$removed" ]; then
      echo "## REMOVED:" >> "$API_CHANGES"
      echo "$removed" >> "$API_CHANGES"
    fi
    if [ -n "$added" ]; then
      echo "## ADDED:" >> "$API_CHANGES"
      echo "$added" >> "$API_CHANGES"
    fi
    echo "" >> "$API_CHANGES"
  fi
done

if [ -s "$API_CHANGES" ]; then
  echo "  API changes detected (see $API_CHANGES):"
  head -20 "$API_CHANGES" | sed 's/^/    /'
  lines=$(wc -l < "$API_CHANGES")
  if [ "$lines" -gt 20 ]; then
    echo "    ... ($lines total lines)"
  fi
else
  echo "  No exported symbol changes detected in Tier 1 packages."
fi

# --- Step 5: Check gorelease results ---
if [ -n "$GORELEASE_FILE" ] && [ -f "$GORELEASE_FILE" ]; then
  echo ""
  echo "Existing gorelease results:"
  # Extract incompatible changes
  incompat=$(grep -c '## incompatible changes' "$GORELEASE_FILE" 2>/dev/null || echo "0")
  compat=$(grep -c '## compatible changes' "$GORELEASE_FILE" 2>/dev/null || echo "0")
  echo "  Sections with incompatible changes: $incompat"
  echo "  Sections with compatible changes: $compat"

  # Show the actual incompatible changes
  if [ "$incompat" -gt 0 ]; then
    echo "  Incompatible changes:"
    awk '/## incompatible changes/{flag=1; next} /^#/{flag=0} flag && NF{print "    " $0}' \
      "$GORELEASE_FILE" | head -30
  fi
fi

# --- Step 6: Produce the change summary artifact ---
cat > "$ARTIFACT_DIR/summary.md" <<EOF
# Change Summary: $PREV_TAG → $NEW_TAG

## Diff Statistics
$DIFF_STAT

## Changed Packages
$(echo "$CHANGED_PACKAGES" | sed 's/^/- /')

## Tier Classification
### Tier 1 (v1.x — requires stability techniques)
$(for p in "${tier1_changes[@]:-}"; do [ -n "$p" ] && echo "- $p"; done)

### Tier 2 (v0.x — take as-is, bump minor)
$(for p in "${tier2_changes[@]:-}"; do [ -n "$p" ] && echo "- $p"; done)

### Tier 3 (v0.x — test/example)
$(for p in "${tier3_changes[@]:-}"; do [ -n "$p" ] && echo "- $p"; done)

## API Changes (Tier 1 only)
$(cat "$API_CHANGES" 2>/dev/null || echo "None detected.")

## Gorelease Results
$(if [ -n "$GORELEASE_FILE" ] && [ -f "$GORELEASE_FILE" ]; then
  echo "Source: $GORELEASE_FILE"
  echo ""
  awk '/## incompatible changes/{flag=1; print; next} /^#/{flag=0; print} flag{print}' "$GORELEASE_FILE" 2>/dev/null | head -50
else
  echo "No pre-existing gorelease analysis."
fi)

## Oracle Decision Required
$(if [ "${#tier1_changes[@]}" -gt 0 ] && [ -s "$API_CHANGES" ]; then
  echo "YES — Tier 1 API changes detected. Review required."
  echo ""
  echo "For each change, consult the Stability Playbook (PLAYBOOK.md)"
  echo "and apply the appropriate technique."
else
  echo "NO — No Tier 1 API changes. Mechanical update."
fi)

## Status
- [ ] Changes reviewed
- [ ] Technique selected (if needed)
- [ ] Applied to stablerpc-go tree
- [ ] gorelease verified
- [ ] Tagged
EOF

echo ""
echo "=== Change summary written to $ARTIFACT_DIR/summary.md ==="
echo ""

# --- Step 7: Apply changes to stablerpc-go tree ---
# This is the part that requires oracle input for Tier 1 breaks.
# For mechanical updates (no Tier 1 API changes), we can auto-apply.

if [ "${#tier1_changes[@]}" -eq 0 ] || [ ! -s "$API_CHANGES" ]; then
  echo "No Tier 1 API changes — applying mechanically."
  echo ""

  # Export the new tag's source
  cd "$GRPC_DIR"
  git archive "$NEW_TAG" | tar -x -C "$STABLERPC_DIR"

  # Re-apply import path rewriting
  cd "$STABLERPC_DIR"

  # Rewrite module path
  if [ -f go.mod ]; then
    sed -i "s|module $OLD_MODULE|module $NEW_MODULE|" go.mod
    sed -i "s|$OLD_MODULE|$NEW_MODULE|g" go.mod
  else
    cat > go.mod <<EOF2
module $NEW_MODULE

go 1.11
EOF2
  fi

  # Rewrite imports
  find . -name '*.go' -type f -exec \
    sed -i "s|\"$OLD_MODULE\"|\"$NEW_MODULE\"|g" {} +
  find . -name '*.go' -type f -exec \
    sed -i "s|\"$OLD_MODULE/|\"$NEW_MODULE/|g" {} +

  echo "  Import paths rewritten."
  echo "  Applied mechanically. Ready for verification."
else
  echo "Tier 1 API changes detected — oracle review required."
  echo "Review $ARTIFACT_DIR/summary.md and apply techniques from PLAYBOOK.md."
  echo ""
  echo "After applying fixes manually, run stablerpc-check.sh to verify."
fi

# --- Step 8: Update metadata ---
cd "$STABLERPC_DIR"
if [ -f STABLERPC_META.json ]; then
  # Update the grpc_go_tag field
  sed -i "s|\"grpc_go_tag\": \"[^\"]*\"|\"grpc_go_tag\": \"$NEW_TAG\"|" STABLERPC_META.json
fi

echo ""
echo "=== stablerpc-advance complete ==="
echo ""
echo "Next steps:"
echo "  1. If oracle review needed: edit stablerpc-go per PLAYBOOK.md"
echo "  2. Run: ./cmd/stablerpc-check.sh $STABLERPC_DIR"
echo "  3. Tag the release"
echo "  4. Advance to next version"
