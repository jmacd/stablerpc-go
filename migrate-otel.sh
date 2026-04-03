#!/bin/bash
# migrate-otel.sh — Migrate all OTel modules from grpc-go to stablerpc-go
set -euo pipefail

BASE="$(cd "$(dirname "$0")" && pwd)"
OTEL="$BASE/opentelemetry-go"
TERMINAL="$BASE/terminal-release"
STABLE="$BASE/output"
PROTO="$BASE/opentelemetry-proto-otlp"

# All OTel go.mod files that use grpc
MODS=(
  "exporters/otlp/otlptrace/otlptracegrpc"
  "exporters/otlp/otlplog/otlploggrpc"
  "exporters/otlp/otlpmetric/otlpmetricgrpc"
  "exporters/otlp/otlptrace/otlptracehttp"
  "exporters/otlp/otlplog/otlploghttp"
  "exporters/otlp/otlpmetric/otlpmetrichttp"
  "bridge/opentracing"
)

echo "=== Migrating OTel modules ==="

for mod in "${MODS[@]}"; do
  dir="$OTEL/$mod"
  echo ""
  echo "--- $mod ---"
  cd "$dir"

  # Add replace directives
  go mod edit -replace "google.golang.org/grpc=$TERMINAL"
  go mod edit -replace "go.stablerpc.io/grpc=$STABLE"
  go mod edit -replace "go.opentelemetry.io/proto/otlp=$PROTO"

  # Rewrite imports in all .go files
  find . -name "*.go" -exec sed -i \
    's|"google.golang.org/grpc"|"go.stablerpc.io/grpc"|g;
     s|"google.golang.org/grpc/|"go.stablerpc.io/grpc/|g' {} +

  # Tidy
  go mod tidy 2>&1 | tail -3 || true

  # Build
  if go build ./... 2>&1; then
    echo "  ✅ BUILD OK"
  else
    echo "  ❌ BUILD FAILED"
    continue
  fi

  # Test (short mode)
  if go test -count=1 -short ./... 2>&1 | tail -1; then
    echo "  ✅ TESTS OK"
  else
    echo "  ⚠️  SOME TESTS FAILED"
  fi
done

echo ""
echo "=== Migration complete ==="
