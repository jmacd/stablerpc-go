#!/usr/bin/env bash
#
# stablerpc-gomod-synth: Synthesize and solve go.mod files for pre-module grpc-go tags.
#
# For each pre-module grpc-go tag (v1.0.0 through v1.14.0):
#   1. Export the source to a temp directory
#   2. Create a minimal go.mod with module declaration
#   3. Rewrite imports to stablerpc.io/grpc
#   4. Run go mod tidy to resolve all dependencies
#   5. Save the solved go.mod and go.sum to gomod-synth/<tag>/
#
# The results are committed artifacts that make the init/advance scripts
# deterministic and reproducible without network access.
#
# Usage:
#   ./cmd/stablerpc-gomod-synth.sh [tag]   # single tag, or all if omitted
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
GRPC_DIR="$PROJECT_DIR/grpc-go"
OUTPUT_DIR="$PROJECT_DIR/gomod-synth"

OLD_MODULE="google.golang.org/grpc"
NEW_MODULE="stablerpc.io/grpc"

SINGLE_TAG="${1:-}"

# All pre-module tags
ALL_PRE_MOD_TAGS=($(
  cd "$GRPC_DIR" &&
  git tag | grep -E '^v1\.[0-9]+\.[0-9]+$' | sort -V |
  awk '/^v1\.0\.0$/,/^v1\.14\.0$/'
))

if [ -n "$SINGLE_TAG" ]; then
  TAGS=("$SINGLE_TAG")
else
  TAGS=("${ALL_PRE_MOD_TAGS[@]}")
fi

mkdir -p "$OUTPUT_DIR"

echo "=== stablerpc-gomod-synth ==="
echo "Tags to process: ${#TAGS[@]}"
echo "Output: $OUTPUT_DIR"
echo ""

SUMMARY=""
FAIL_COUNT=0

for tag in "${TAGS[@]}"; do
  echo "--- $tag ---"
  WORK="/tmp/stablerpc-synth-$$-$tag"
  TAG_DIR="$OUTPUT_DIR/$tag"
  mkdir -p "$TAG_DIR"

  # Export source
  cd "$GRPC_DIR"
  rm -rf "$WORK"
  mkdir -p "$WORK"
  git archive "$tag" | tar -x -C "$WORK"
  cd "$WORK"

  # Create go.mod
  cat > go.mod <<EOF
module $NEW_MODULE

go 1.22
EOF

  # Rewrite imports
  find . -name '*.go' -type f -exec \
    sed -i "s|\"$OLD_MODULE\"|\"$NEW_MODULE\"|g" {} +
  find . -name '*.go' -type f -exec \
    sed -i "s|\"$OLD_MODULE/|\"$NEW_MODULE/|g" {} +

  # Resolve dependencies
  TIDY_OUT=$(go mod tidy 2>&1) || true

  # Check if go.mod was solved
  if grep -q '^require' go.mod 2>/dev/null; then
    # Count dependencies
    DEP_COUNT=$(grep -cE '^\t[a-z]' go.mod 2>/dev/null || echo "0")
    echo "  ✓ Solved ($DEP_COUNT dependencies)"

    # Copy results
    cp go.mod "$TAG_DIR/go.mod"
    cp go.sum "$TAG_DIR/go.sum" 2>/dev/null || true

    # Also try a build to verify
    BUILD_OUT=$(go build ./... 2>&1) || true
    BUILD_ERRS=$(echo "$BUILD_OUT" | grep -c 'no required module\|cannot find' || true)
    if [ "$BUILD_ERRS" -eq 0 ]; then
      echo "  ✓ Build clean"
      SUMMARY="$SUMMARY\n$tag: OK ($DEP_COUNT deps, build clean)"
    else
      echo "  ⚠ Build has $BUILD_ERRS unresolved imports"
      echo "$BUILD_OUT" | grep 'no required module\|cannot find' | head -5 | sed 's/^/    /'
      SUMMARY="$SUMMARY\n$tag: PARTIAL ($DEP_COUNT deps, $BUILD_ERRS unresolved)"
    fi
  else
    echo "  ✗ Failed to resolve"
    echo "$TIDY_OUT" | tail -5 | sed 's/^/    /'
    FAIL_COUNT=$((FAIL_COUNT + 1))
    SUMMARY="$SUMMARY\n$tag: FAILED"
  fi

  # Cleanup
  rm -rf "$WORK"
done

echo ""
echo "=== Summary ==="
echo -e "$SUMMARY"
echo ""
echo "Results in: $OUTPUT_DIR/"
echo "Failed: $FAIL_COUNT / ${#TAGS[@]}"
echo ""
echo "To use: copy gomod-synth/<tag>/go.mod into stablerpc-go/ after init/advance."
