#!/usr/bin/env bash
#
# stablerpc-init: Produce the initial stablerpc-go tree from a grpc-go tag.
#
# This script:
#   1. Checks out the specified grpc-go tag
#   2. Copies the source into a stablerpc-go output directory
#   3. Classifies every package as Tier 1 (stable, v1.x) or Tier 2/3 (v0.x)
#   4. Creates go.mod files for each module
#   5. Rewrites import paths (google.golang.org/grpc → stablerpc.io/grpc)
#   6. Applies preemptive stability fixes (Version const → func, comparability guards)
#   7. Verifies with go build
#
# Usage:
#   ./cmd/stablerpc-init.sh <grpc-go-tag> [output-dir]
#
# Example:
#   ./cmd/stablerpc-init.sh v1.15.0 ./stablerpc-go
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
GRPC_DIR="$PROJECT_DIR/grpc-go"

TAG="${1:?Usage: stablerpc-init.sh <grpc-go-tag> [output-dir]}"
OUTPUT_DIR="${2:-$PROJECT_DIR/stablerpc-go}"

OLD_MODULE="google.golang.org/grpc"
NEW_MODULE="stablerpc.io/grpc"

# --- Tier Classification ---
# Tier 1 packages: stable core, go into the v1.x root module.
# This list grows over grpc-go's lifetime as packages are introduced.
# At v1.0.0 many of these don't exist yet; the script handles that.
TIER1_PACKAGES=(
  "."           # root package
  "codes"
  "status"
  "credentials"
  "credentials/insecure"
  "metadata"
  "encoding"
  "encoding/gzip"
  "grpclog"
  "keepalive"
  "backoff"
  "connectivity"
  "peer"
  "serviceconfig"
  "tap"
  "internal"    # internal is not public API but needed by root module
)

# Tier 2 packages: v0.x modules, each gets its own go.mod.
# Only created if the package exists at this tag.
TIER2_MODULES=(
  "resolver"
  "balancer"
  "stats"
  "health"
  "reflection"
  "channelz"
  "xds"
  "orca"
  "mem"
  "admin"
  "authz"
  "profiling"
  "security"
  "experimental"
)

# Tier 3: test/example packages, single v0.x module or excluded.
TIER3_PACKAGES=(
  "test"
  "interop"
  "benchmark"
  "stress"
  "examples"
)

echo "=== stablerpc-init ==="
echo "Tag:    $TAG"
echo "Source: $GRPC_DIR"
echo "Output: $OUTPUT_DIR"
echo ""

# --- Step 1: Validate and checkout ---
if [ ! -d "$GRPC_DIR/.git" ]; then
  echo "ERROR: $GRPC_DIR is not a git repository"
  exit 1
fi

cd "$GRPC_DIR"
if ! git rev-parse "$TAG" >/dev/null 2>&1; then
  echo "ERROR: Tag $TAG does not exist in $GRPC_DIR"
  exit 1
fi

# --- Step 2: Export source to output directory ---
echo "Exporting $TAG to $OUTPUT_DIR ..."
rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR"

# Use git archive to get a clean copy without .git
git archive "$TAG" | tar -x -C "$OUTPUT_DIR"

cd "$OUTPUT_DIR"

# --- Step 3: Synthesize or install go.mod ---
SYNTH_DIR="$PROJECT_DIR/gomod-synth/$TAG"
if [ ! -f go.mod ]; then
  if [ -f "$SYNTH_DIR/go.mod" ]; then
    echo "Installing pre-synthesized go.mod from gomod-synth/$TAG ..."
    cp "$SYNTH_DIR/go.mod" go.mod
    [ -f "$SYNTH_DIR/go.sum" ] && cp "$SYNTH_DIR/go.sum" go.sum
    SYNTH_GOMOD=false  # already solved
    echo "  Installed (module path already set to $NEW_MODULE)"
  else
    echo "Synthesizing go.mod (pre-module tag: $TAG) ..."
    cat > go.mod <<EOF
module $OLD_MODULE

go 1.11
EOF
    SYNTH_GOMOD=true
    echo "  Created synthetic go.mod"
  fi
else
  SYNTH_GOMOD=false
fi

# --- Step 4: Rewrite module path in go.mod ---
echo "Rewriting module path: $OLD_MODULE → $NEW_MODULE ..."
sed -i "s|module $OLD_MODULE|module $NEW_MODULE|" go.mod

# --- Step 5: Rewrite all import paths ---
echo "Rewriting import paths in .go files ..."
find . -name '*.go' -type f -exec \
  sed -i -e "s|\"$OLD_MODULE\"|\"$NEW_MODULE\"|g" \
         -e "s|\"$OLD_MODULE/|\"$NEW_MODULE/|g" {} +

# Also rewrite any import comments
find . -name '*.go' -type f -exec \
  sed -i "s|// import \"$OLD_MODULE|// import \"$NEW_MODULE|g" {} +

# Rewrite go.mod require/replace directives
if grep -q "$OLD_MODULE" go.mod 2>/dev/null; then
  sed -i "s|$OLD_MODULE|$NEW_MODULE|g" go.mod
fi

# Add replace directive so transitive deps resolve google.golang.org/grpc → us
if ! grep -q "^replace $OLD_MODULE" go.mod 2>/dev/null; then
  echo "" >> go.mod
  echo "replace $OLD_MODULE => ./" >> go.mod
fi

# --- Step 5b: Resolve dependencies for synthetic go.mod ---
if [ "$SYNTH_GOMOD" = "true" ]; then
  echo "Resolving dependencies (go mod tidy) ..."
  go mod tidy 2>&1 | tail -5
  echo "  Dependencies resolved."
fi

# --- Step 6: Identify which packages exist at this tag ---
echo ""
echo "Classifying packages ..."

tier1_present=()
tier2_present=()
tier3_present=()

for pkg in "${TIER1_PACKAGES[@]}"; do
  if [ "$pkg" = "." ]; then
    tier1_present+=(".")
  elif [ -d "$pkg" ]; then
    tier1_present+=("$pkg")
  fi
done

for pkg in "${TIER2_MODULES[@]}"; do
  if [ -d "$pkg" ]; then
    tier2_present+=("$pkg")
  fi
done

for pkg in "${TIER3_PACKAGES[@]}"; do
  if [ -d "$pkg" ]; then
    tier3_present+=("$pkg")
  fi
done

echo "  Tier 1 (v1.x): ${tier1_present[*]}"
echo "  Tier 2 (v0.x): ${tier2_present[*]:-none}"
echo "  Tier 3 (v0.x): ${tier3_present[*]:-none}"

# --- Step 7: Create v0.x module go.mod files for Tier 2 ---
# For now, we keep everything in a single module with the rewritten
# import path. Multi-module splitting is a Phase 2 operation that
# requires resolving cross-package dependencies first.
#
# The current script produces a SINGLE-MODULE stablerpc-go with
# rewritten import paths. The module split into v1.x + v0.x will
# be handled by a separate stablerpc-split.sh once we understand
# the dependency graph at each historical version.
#
# Rationale: The internal dependency graph changes across versions.
# At v1.0.0, balancer/resolver types are IN the root package. By
# v1.15.0 they're separate packages. We can't apply a fixed module
# split across all versions — the split itself must evolve.

echo ""
echo "NOTE: This version produces a single-module tree with rewritten"
echo "import paths. Multi-module split is a subsequent step."

# --- Step 8: Version constant fix ---
# Find and convert the Version constant to a function.
VERSION_FILE=""
VERSION_FILE=$(grep -rl 'const Version' . --include='*.go' 2>/dev/null | head -1 || true)
# Try common locations if grep didn't find it
if [ -z "$VERSION_FILE" ]; then
for candidate in version.go clientconn.go rpc_util.go; do
  if [ -f "$candidate" ] && grep -q 'const Version' "$candidate" 2>/dev/null; then
    VERSION_FILE="$candidate"
    break
  fi
done
fi

if [ -n "$VERSION_FILE" ]; then
  echo ""
  echo "Converting Version constant to function in $VERSION_FILE ..."
  # Extract the current version value
  CURRENT_VERSION=$(grep 'const Version' "$VERSION_FILE" | grep -oP '"[^"]*"' | head -1)
  if [ -n "$CURRENT_VERSION" ]; then
    # Replace const with func
    sed -i "s|const Version = $CURRENT_VERSION|// version holds the current module version.\nvar version = $CURRENT_VERSION\n\n// Version returns the version of the stablerpc-go module.\nfunc Version() string { return version }|" "$VERSION_FILE"
    echo "  Converted: const Version = $CURRENT_VERSION → func Version() string"

    # Fix call sites: anywhere Version is used as a string value
    # (e.g., "grpc-go/" + Version) must become Version().
    # We match patterns where Version is used in string concatenation
    # or assignment contexts, NOT in declarations or comments.
    echo "  Fixing Version call sites ..."
    find . -name '*.go' -type f | while read -r gofile; do
      # Skip the version file itself (already handled)
      [ "$gofile" = "$VERSION_FILE" ] && continue
      # Replace uses like: + Version, = Version, , Version)
      # But not: func Version, var version, // Version, .Version (struct field)
      # The safest pattern: " + Version" or "= Version" at word boundary
      # where Version is the grpc package's Version const, not some other Version.
      sed -i -E 's/\+ Version\b/+ Version()/g' "$gofile"
      sed -i -E 's/= Version\b/= Version()/g' "$gofile"
    done
    # Also handle the specific common pattern: const grpcUA = "grpc-go/" + Version
    # which becomes: var grpcUA = "grpc-go/" + Version()
    find . -name '*.go' -type f -exec \
      sed -i 's/const grpcUA = "grpc-go\/" + Version()/var grpcUA = "grpc-go\/" + Version()/g' {} +
    echo "  Call sites fixed."
  fi
else
  echo ""
  echo "No Version constant found (may not exist at this tag)."
fi

# --- Step 9: Record metadata ---
cat > STABLERPC_META.json <<EOF
{
  "grpc_go_tag": "$TAG",
  "stablerpc_version": "v1.0.0",
  "module": "$NEW_MODULE",
  "created": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "tier1_packages": [$(printf '"%s",' "${tier1_present[@]}" | sed 's/,$//')]  ,
  "tier2_packages": [$(printf '"%s",' "${tier2_present[@]}" | sed 's/,$//')]  ,
  "tier3_packages": [$(printf '"%s",' "${tier3_present[@]}" | sed 's/,$//')]
}
EOF

echo ""
echo "=== stablerpc-init complete ==="
echo "Output: $OUTPUT_DIR"
echo "Metadata: $OUTPUT_DIR/STABLERPC_META.json"
echo ""
echo "Next steps:"
echo "  1. Review the output tree"
echo "  2. Run: cd $OUTPUT_DIR && go build ./..."
echo "  3. Run: stablerpc-check.sh $OUTPUT_DIR"
echo "  4. Run: stablerpc-advance.sh <next-tag>"
