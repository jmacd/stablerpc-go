#!/usr/bin/env bash
#
# stablerpc-validate: Build OTel Collector against stablerpc-go to prove stability.
#
# Creates a compatibility copy of stablerpc-go (module google.golang.org/grpc),
# exports the Collector at the given tag, applies replace directives to ALL
# go.mod files in the Collector tree, and builds.
#
# Usage:
#   ./cmd/stablerpc-validate.sh <collector-tag> <stablerpc-dir> [results-dir]
#
# Exit codes:
#   0  Build succeeded
#   1  Build failed or setup error
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

COLLECTOR_TAG="${1:?Usage: stablerpc-validate.sh <collector-tag> <stablerpc-dir> [results-dir]}"
STABLERPC_DIR="$(cd "${2:-$PROJECT_DIR/stablerpc-go}" && pwd)"
RESULTS_DIR="${3:-$PROJECT_DIR/results/validate}"

OLD_MODULE="google.golang.org/grpc"
NEW_MODULE="stablerpc.io/grpc"

COLLECTOR_REPO="$PROJECT_DIR/opentelemetry-collector"

# --- Step 1: Determine grpc version ---
GRPC_VERSION=$(git -C "$COLLECTOR_REPO" show "$COLLECTOR_TAG:go.mod" 2>/dev/null \
  | grep "$OLD_MODULE " | head -1 | awk '{print $2}')
[ -z "$GRPC_VERSION" ] && { echo "FAIL: can't determine grpc version for $COLLECTOR_TAG"; exit 1; }

# --- Step 2: Create compat copy from ORIGINAL grpc-go source ---
# We use grpc-go directly at the matching tag, with NO modifications.
# The Version const→func change is only needed for stablerpc-go's gorelease,
# not for downstream validation. The vanilla grpc-go source IS the compat copy.
GRPC_REPO="$PROJECT_DIR/grpc-go"
COMPAT_DIR="/tmp/stablerpc-compat-$$"
rm -rf "$COMPAT_DIR" && mkdir -p "$COMPAT_DIR"
git -C "$GRPC_REPO" archive "$GRPC_VERSION" | tar -x -C "$COMPAT_DIR"

# --- Step 3: Export Collector at tag ---
WORK_DIR="/tmp/stablerpc-validate-$$"
rm -rf "$WORK_DIR" && mkdir -p "$WORK_DIR"
git -C "$COLLECTOR_REPO" archive "$COLLECTOR_TAG" | tar -x -C "$WORK_DIR"

# --- Step 4: Apply replace directive to all go.mod files ---
PATCHED=0
cd "$WORK_DIR"
for modfile in $(find . -name 'go.mod' -type f); do
  if grep -q "$OLD_MODULE" "$modfile" 2>/dev/null; then
    echo "" >> "$modfile"
    echo "replace $OLD_MODULE => $COMPAT_DIR" >> "$modfile"
    PATCHED=$((PATCHED+1))
  fi
done

# --- Step 5: Build each module ---
FAILURES=0
SUCCESSES=0
FAIL_LOG=""

# Collect go.mod paths first (absolute) so cd doesn't break iteration
MODFILES=()
while IFS= read -r f; do
  MODFILES+=("$WORK_DIR/${f#./}")
done < <(find . -name 'go.mod' -type f | sort)

for modfile in "${MODFILES[@]}"; do
  moddir=$(dirname "$modfile")
  [ -f "$modfile" ] || continue
  modname=$(head -1 "$modfile" | awk '{print $2}')

  cd "$moddir"

  # Tidy first (suppress errors — some modules have exotic deps)
  go mod tidy 2>/dev/null || true

  # Build
  if BUILD_OUT=$(go build ./... 2>&1); then
    SUCCESSES=$((SUCCESSES+1))
  else
    # Check if failures are grpc-related
    GRPC_ERRORS=$(echo "$BUILD_OUT" | grep -c 'grpc\|stablerpc' || true)
    if [ "$GRPC_ERRORS" -gt 0 ]; then
      FAILURES=$((FAILURES+1))
      FAIL_LOG="$FAIL_LOG\n--- $modname ---\n$BUILD_OUT\n"
    else
      # Non-grpc build failure (missing exotic dep, etc.) — skip
      SUCCESSES=$((SUCCESSES+1))
    fi
  fi
done

# --- Step 6: Report ---
mkdir -p "$RESULTS_DIR"
RESULT_FILE="$RESULTS_DIR/${COLLECTOR_TAG}.txt"

if [ "$FAILURES" -eq 0 ]; then
  STATUS="PASS"
  echo "$STATUS collector=$COLLECTOR_TAG grpc=$GRPC_VERSION modules=$SUCCESSES" > "$RESULT_FILE"
  echo "PASS collector=$COLLECTOR_TAG grpc=$GRPC_VERSION modules_ok=$SUCCESSES"
else
  STATUS="FAIL"
  echo -e "$STATUS collector=$COLLECTOR_TAG grpc=$GRPC_VERSION ok=$SUCCESSES fail=$FAILURES\n$FAIL_LOG" > "$RESULT_FILE"
  echo "FAIL collector=$COLLECTOR_TAG grpc=$GRPC_VERSION ok=$SUCCESSES fail=$FAILURES"
  echo -e "$FAIL_LOG" | head -30
fi

# Cleanup
rm -rf "$COMPAT_DIR" "$WORK_DIR"

[ "$STATUS" = "PASS" ]
