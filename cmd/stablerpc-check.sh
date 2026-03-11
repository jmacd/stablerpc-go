#!/usr/bin/env bash
#
# stablerpc-check: Verify the current stablerpc-go tree.
#
# This script:
#   1. Runs go build on all packages
#   2. Runs go vet on all packages
#   3. Runs gorelease if a previous version tag is available
#   4. Reports any issues
#
# Usage:
#   ./cmd/stablerpc-check.sh [stablerpc-dir] [--base=<previous-tag>]
#
# Example:
#   ./cmd/stablerpc-check.sh ./stablerpc-go --base=v1.0.0
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

STABLERPC_DIR="${1:-$PROJECT_DIR/stablerpc-go}"
BASE_TAG=""

# Parse optional --base flag
for arg in "$@"; do
  case "$arg" in
    --base=*)
      BASE_TAG="${arg#--base=}"
      ;;
  esac
done

GORELEASE="${GORELEASE:-$(command -v gorelease 2>/dev/null || echo "$HOME/go/bin/gorelease")}"

echo "=== stablerpc-check ==="
echo "Directory: $STABLERPC_DIR"
echo ""

if [ ! -d "$STABLERPC_DIR" ]; then
  echo "ERROR: $STABLERPC_DIR does not exist"
  exit 1
fi

if [ ! -f "$STABLERPC_DIR/go.mod" ]; then
  echo "ERROR: $STABLERPC_DIR/go.mod not found"
  exit 1
fi

cd "$STABLERPC_DIR"

# --- Check 1: Module info ---
echo "--- Module Info ---"
head -3 go.mod
echo ""

# --- Check 2: go build ---
echo "--- go build ./... ---"
BUILD_OUTPUT=$(go build ./... 2>&1) && BUILD_OK=true || BUILD_OK=false
if $BUILD_OK; then
  echo "  ✓ Build succeeded"
else
  echo "  ✗ Build FAILED:"
  echo "$BUILD_OUTPUT" | head -30 | sed 's/^/    /'
fi
echo ""

# --- Check 3: go vet ---
echo "--- go vet ./... ---"
VET_OUTPUT=$(go vet ./... 2>&1) && VET_OK=true || VET_OK=false
if $VET_OK; then
  echo "  ✓ Vet passed"
else
  echo "  ✗ Vet FAILED:"
  echo "$VET_OUTPUT" | head -30 | sed 's/^/    /'
fi
echo ""

# --- Check 4: gorelease (if base provided and gorelease available) ---
if [ -n "$BASE_TAG" ]; then
  if [ -x "$GORELEASE" ]; then
    echo "--- gorelease -base=$BASE_TAG ---"
    GORELEASE_OUTPUT=$("$GORELEASE" -base="$BASE_TAG" 2>&1) && GR_OK=true || GR_OK=false

    if $GR_OK; then
      echo "  ✓ gorelease: compatible"
    else
      echo "  ✗ gorelease: incompatible changes detected"
      echo ""

      # Count incompatible vs compatible sections
      incompat=$(echo "$GORELEASE_OUTPUT" | grep -c '## incompatible changes' || true)
      compat=$(echo "$GORELEASE_OUTPUT" | grep -c '## compatible changes' || true)

      echo "  Incompatible sections: $incompat"
      echo "  Compatible sections: $compat"
      echo ""
      echo "  Details:"
      echo "$GORELEASE_OUTPUT" | head -50 | sed 's/^/    /'
    fi
  else
    echo "--- gorelease ---"
    echo "  SKIPPED: gorelease not found at $GORELEASE"
    echo "  Install with: go install golang.org/x/exp/cmd/gorelease@latest"
  fi
else
  echo "--- gorelease ---"
  echo "  SKIPPED: no --base tag provided"
  echo "  Use: stablerpc-check.sh <dir> --base=<previous-version-tag>"
fi
echo ""

# --- Check 5: Import path verification ---
echo "--- Import Path Check ---"
OLD_IMPORTS=$(grep -r '"google.golang.org/grpc' --include='*.go' -l 2>/dev/null | wc -l)
if [ "$OLD_IMPORTS" -eq 0 ]; then
  echo "  ✓ No old import paths (google.golang.org/grpc) found"
else
  echo "  ✗ $OLD_IMPORTS files still contain old import paths:"
  grep -r '"google.golang.org/grpc' --include='*.go' -l 2>/dev/null | head -10 | sed 's/^/    /'
fi
echo ""

# --- Check 6: Version constant check ---
echo "--- Version Constant Check ---"
CONST_VERSION=$(grep -r 'const Version' --include='*.go' 2>/dev/null || true)
if [ -z "$CONST_VERSION" ]; then
  echo "  ✓ No 'const Version' found (good — should be func)"
else
  echo "  ⚠ 'const Version' still present (should be converted to func):"
  echo "    $CONST_VERSION"
fi

FUNC_VERSION=$(grep -r 'func Version()' --include='*.go' 2>/dev/null || true)
if [ -n "$FUNC_VERSION" ]; then
  echo "  ✓ func Version() found"
fi
echo ""

# --- Summary ---
echo "=== Summary ==="
PASS=true
$BUILD_OK || PASS=false
$VET_OK || PASS=false
[ "$OLD_IMPORTS" -eq 0 ] || PASS=false

if $PASS; then
  echo "  ✓ All checks passed"
else
  echo "  ✗ Some checks failed"
fi
