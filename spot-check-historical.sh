#!/bin/bash
set -euo pipefail

BASE="$(cd "$(dirname "$0")" && pwd)"
OTEL="$BASE/opentelemetry-go"
OUTPUT="$BASE/output"

otel_tag=$1    # e.g., v1.28.0
grpc_ver=$2    # e.g., v1.64.0

echo "============================================"
echo "  Spot-check: OTel $otel_tag (grpc-go $grpc_ver)"
echo "============================================"

# 1. Check out OTel at the historical tag
cd "$OTEL"
git checkout "$otel_tag" -- exporters/otlp/otlptrace/otlptracegrpc/ 2>/dev/null || {
  echo "❌ Could not checkout OTel $otel_tag for otlptracegrpc"
  exit 1
}

# 2. Check out stablerpc-go at the matching version
cd "$OUTPUT"
git checkout "$grpc_ver" 2>/dev/null || {
  echo "❌ No stablerpc tag $grpc_ver"
  cd "$OTEL" && git checkout HEAD -- exporters/otlp/otlptrace/otlptracegrpc/
  exit 1
}

# 3. Rewrite imports
cd "$OTEL/exporters/otlp/otlptrace/otlptracegrpc"
find . -name "*.go" -exec sed -i \
  's|"google.golang.org/grpc"|"go.stablerpc.io/grpc"|g;
   s|"google.golang.org/grpc/|"go.stablerpc.io/grpc/|g' {} +

# 4. Add replace directives
go mod edit -replace "google.golang.org/grpc=$OUTPUT"
go mod edit -replace "go.stablerpc.io/grpc=$OUTPUT"

# 5. Tidy and build
echo "--- go mod tidy ---"
go mod tidy 2>&1 | tail -5 || true

echo "--- go build ---"
if go build ./... 2>&1; then
  echo "✅ BUILD OK: OTel $otel_tag + stablerpc $grpc_ver"
else
  echo "❌ BUILD FAILED: OTel $otel_tag + stablerpc $grpc_ver"
fi

# 6. Restore
cd "$OTEL"
git checkout HEAD -- exporters/otlp/otlptrace/otlptracegrpc/ 2>/dev/null
cd "$OUTPUT"
git checkout master 2>/dev/null

