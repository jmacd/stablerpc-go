#!/bin/bash
# setup-otel-migration.sh — Add replace directives for migration testing
set -euo pipefail

BASE="$(cd "$(dirname "$0")" && pwd)"
OTEL="$BASE/opentelemetry-go"
TERMINAL="$BASE/terminal-release"
STABLE="$BASE/output"
PROTO="$BASE/opentelemetry-proto-otlp"

# All OTel go.mod files that use grpc
MODS=(
  "$OTEL/exporters/otlp/otlptrace/otlptracegrpc/go.mod"
  "$OTEL/exporters/otlp/otlptrace/otlptracehttp/go.mod"
  "$OTEL/exporters/otlp/otlplog/otlploghttp/go.mod"
  "$OTEL/exporters/otlp/otlplog/otlploggrpc/go.mod"
  "$OTEL/exporters/otlp/otlpmetric/otlpmetricgrpc/go.mod"
  "$OTEL/exporters/otlp/otlpmetric/otlpmetrichttp/go.mod"
  "$OTEL/bridge/opentracing/go.mod"
)

# Also patch the proto module
PROTO_MOD="$PROTO/go.mod"

echo "=== Setting up migration test ==="

for mod in "${MODS[@]}" "$PROTO_MOD"; do
  dir=$(dirname "$mod")
  echo "Patching: $mod"
  cd "$dir"

  # Add replace directives
  go mod edit -replace "google.golang.org/grpc=$TERMINAL"
  go mod edit -replace "go.stablerpc.io/grpc=$STABLE"

  # For OTel modules, also replace the proto module
  if [[ "$mod" != "$PROTO_MOD" ]]; then
    go mod edit -replace "go.opentelemetry.io/proto/otlp=$PROTO"
  fi
done

echo ""
echo "=== Running go mod tidy on proto module ==="
cd "$PROTO"
go mod tidy 2>&1 || echo "(tidy warnings OK)"

echo ""
echo "=== Done. Replace directives added. ==="
echo "Next: run go fix on each OTel module."
