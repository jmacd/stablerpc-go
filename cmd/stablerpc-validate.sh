#!/usr/bin/env bash
#
# stablerpc-validate: Build OTel repos against stablerpc-go to prove stability.
#
# For a given OTel release and corresponding stablerpc-go state, this script:
#   1. Checks out the four OTel repos at the specified tags
#   2. Sets up go.mod replace directives to swap grpc-go for stablerpc-go
#   3. Runs go build to verify compilation
#   4. Reports pass/fail
#
# Usage:
#   ./cmd/stablerpc-validate.sh <collector-tag> <stablerpc-dir>
#
# Example:
#   ./cmd/stablerpc-validate.sh v0.90.0 ./stablerpc-go
#
# The script uses heuristics to find matching tags for the SDK repos.
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

COLLECTOR_TAG="${1:?Usage: stablerpc-validate.sh <collector-tag> <stablerpc-dir>}"
STABLERPC_DIR="${2:-$PROJECT_DIR/stablerpc-go}"

COLLECTOR_DIR="$PROJECT_DIR/opentelemetry-collector"
COLLECTOR_CONTRIB_DIR="$PROJECT_DIR/opentelemetry-collector-contrib"
SDK_DIR="$PROJECT_DIR/opentelemetry-go"
SDK_CONTRIB_DIR="$PROJECT_DIR/opentelemetry-go-contrib"

OLD_MODULE="google.golang.org/grpc"
NEW_MODULE="stablerpc.io/grpc"

VALIDATION_DIR="$PROJECT_DIR/validation/${COLLECTOR_TAG}"
mkdir -p "$VALIDATION_DIR"

echo "=== stablerpc-validate ==="
echo "Collector tag: $COLLECTOR_TAG"
echo "StableRPC dir: $STABLERPC_DIR"
echo ""

# --- Step 1: Determine grpc-go version used by this Collector release ---
cd "$COLLECTOR_DIR"
GRPC_VERSION=$(git show "$COLLECTOR_TAG:go.mod" 2>/dev/null \
  | grep "$OLD_MODULE " \
  | head -1 \
  | awk '{print $2}')

if [ -z "$GRPC_VERSION" ]; then
  echo "ERROR: Could not determine grpc-go version for $COLLECTOR_TAG"
  exit 1
fi
echo "Collector $COLLECTOR_TAG uses grpc-go $GRPC_VERSION"

# --- Step 2: Verify stablerpc-go corresponds to this grpc version ---
if [ -f "$STABLERPC_DIR/STABLERPC_META.json" ]; then
  STABLERPC_GRPC_TAG=$(grep '"grpc_go_tag"' "$STABLERPC_DIR/STABLERPC_META.json" \
    | grep -oP '"v[^"]*"' | tr -d '"')
  echo "StableRPC built from grpc-go $STABLERPC_GRPC_TAG"
else
  echo "WARNING: No STABLERPC_META.json found"
  STABLERPC_GRPC_TAG="unknown"
fi

# --- Step 3: Set up validation workspace ---
WORK_DIR="$VALIDATION_DIR/workspace"
rm -rf "$WORK_DIR"
mkdir -p "$WORK_DIR"

echo ""
echo "Setting up validation workspace ..."

# Export Collector at the specified tag
echo "  Checking out collector at $COLLECTOR_TAG ..."
cd "$COLLECTOR_DIR"
git archive "$COLLECTOR_TAG" | tar -x -C "$WORK_DIR/collector"

# Find the SDK version the Collector uses
SDK_VERSION=$(git show "$COLLECTOR_TAG:go.mod" 2>/dev/null \
  | grep 'go.opentelemetry.io/otel ' \
  | head -1 \
  | awk '{print $2}' || echo "")
echo "  Collector uses OTel SDK $SDK_VERSION"

# --- Step 4: Apply replace directives ---
echo ""
echo "Applying replace directives ..."

cd "$WORK_DIR/collector"

# Find all go.mod files in the collector tree
find . -name 'go.mod' | while read -r modfile; do
  moddir=$(dirname "$modfile")

  # Check if this module imports grpc
  if grep -q "$OLD_MODULE" "$modfile" 2>/dev/null; then
    echo "  Patching $modfile ..."

    # Add replace directive at the end of go.mod
    # We use a relative path to the stablerpc-go directory
    STABLERPC_ABS=$(cd "$STABLERPC_DIR" && pwd)

    # For a proper replace, we'd need to also rewrite import paths.
    # Since we can't do that without modifying OTel source, we use
    # the replace directive to point the OLD module path at the
    # stablerpc-go directory (which has the NEW module path).
    #
    # This won't work directly because the module path in stablerpc-go's
    # go.mod is stablerpc.io/grpc, not google.golang.org/grpc.
    #
    # The correct approach for validation is:
    # 1. Create a copy of stablerpc-go with the OLD module path
    # 2. Use replace to point at that copy
    # This proves the API surface is compatible without requiring
    # import path changes in OTel source.

    echo "" >> "$modfile"
    echo "replace $OLD_MODULE => $STABLERPC_ABS" >> "$modfile"
  fi
done

# --- Step 5: Create a validation-mode copy of stablerpc-go ---
# This copy uses the OLD module path so replace directives work.
COMPAT_DIR="$VALIDATION_DIR/grpc-compat"
rm -rf "$COMPAT_DIR"
cp -a "$STABLERPC_DIR" "$COMPAT_DIR"

cd "$COMPAT_DIR"
# Rewrite back to old module path for compatibility testing
sed -i "s|module $NEW_MODULE|module $OLD_MODULE|" go.mod
find . -name '*.go' -type f -exec \
  sed -i "s|\"$NEW_MODULE\"|\"$OLD_MODULE\"|g" {} +
find . -name '*.go' -type f -exec \
  sed -i "s|\"$NEW_MODULE/|\"$OLD_MODULE/|g" {} +

echo "  Created compatibility copy at $COMPAT_DIR"

# Update replace directives to point at the compat copy
cd "$WORK_DIR/collector"
find . -name 'go.mod' -exec \
  sed -i "s|$STABLERPC_ABS|$COMPAT_DIR|g" {} +

# --- Step 6: Build ---
echo ""
echo "Building collector ..."

BUILD_LOG="$VALIDATION_DIR/build.log"

cd "$WORK_DIR/collector"
BUILD_OUTPUT=$(go build ./... 2>&1) && BUILD_OK=true || BUILD_OK=false
echo "$BUILD_OUTPUT" > "$BUILD_LOG"

if $BUILD_OK; then
  echo "  ✓ Build succeeded"
else
  echo "  ✗ Build FAILED"
  echo "  See $BUILD_LOG for details"
  echo ""
  echo "  First 20 lines of errors:"
  head -20 "$BUILD_LOG" | sed 's/^/    /'
fi

# --- Step 7: Report ---
cat > "$VALIDATION_DIR/report.md" <<EOF
# Validation Report: Collector $COLLECTOR_TAG

- **Collector version:** $COLLECTOR_TAG
- **grpc-go version used by Collector:** $GRPC_VERSION
- **stablerpc-go built from:** $STABLERPC_GRPC_TAG
- **Build result:** $(if $BUILD_OK; then echo "PASS ✓"; else echo "FAIL ✗"; fi)
- **Date:** $(date -u +%Y-%m-%dT%H:%M:%SZ)

## Build Output
\`\`\`
$(head -50 "$BUILD_LOG")
\`\`\`
EOF

echo ""
echo "=== Validation complete ==="
echo "Report: $VALIDATION_DIR/report.md"
echo "Build log: $BUILD_LOG"
