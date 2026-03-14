#!/bin/bash
# Search grpc-go source at a specific git tag for a pattern.
# Usage: grpc-search.sh <tag> <pattern> [file-glob]
#
# Examples:
#   grpc-search.sh v1.12.2 ChannelzMetric
#   grpc-search.sh v1.34.0 "type MethodConfig" "*.go"
#   grpc-search.sh v1.30.0 "internal/serviceconfig"
set -euo pipefail

TAG="${1:?Usage: grpc-search.sh <tag> <pattern> [file-glob]}"
PATTERN="${2:?Usage: grpc-search.sh <tag> <pattern> [file-glob]}"
GLOB="${3:-*.go}"

REPO_DIR="$(cd "$(dirname "$0")/.." && pwd)/grpc-go"

if [ ! -d "$REPO_DIR" ]; then
    echo "ERROR: grpc-go repo not found at $REPO_DIR" >&2
    exit 1
fi

# Use git grep to search the tree at the given tag.
# This avoids checkout and works with read-only repos.
cd "$REPO_DIR"
echo "=== $TAG: grep '$PATTERN' in $GLOB ==="
git grep -n "$PATTERN" "$TAG" -- "$GLOB" 2>/dev/null | grep -v vendor/ | head -40
