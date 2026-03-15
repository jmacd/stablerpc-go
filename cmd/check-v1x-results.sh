#!/bin/bash
# check-v1x-results.sh — Check gorelease results filtered to v1.x packages only.
#
# Only counts incompatible changes in packages that OTel repos actually import.
# Everything else is v0.x and expected to have breaks.
#
# Usage: bash cmd/check-v1x-results.sh [results_dir]

set -euo pipefail

RESULTS_DIR="${1:-results/gorelease/latest}"

if [ -L "$RESULTS_DIR/latest" ]; then
    RESULTS_DIR="$RESULTS_DIR/latest"
fi

if [ ! -d "$RESULTS_DIR" ]; then
    echo "No results directory: $RESULTS_DIR"
    exit 1
fi

# v1.x packages: exact packages imported by OTel repos.
# Sub-sub-packages (credentials/alts/*, balancer/grpclb/*, etc.) are v0.x.
V1X_PKGS=(
    "go.stablerpc.io/grpc"
    "go.stablerpc.io/grpc/backoff"
    "go.stablerpc.io/grpc/balancer"
    "go.stablerpc.io/grpc/codes"
    "go.stablerpc.io/grpc/connectivity"
    "go.stablerpc.io/grpc/credentials"
    "go.stablerpc.io/grpc/credentials/insecure"
    "go.stablerpc.io/grpc/encoding"
    "go.stablerpc.io/grpc/encoding/gzip"
    "go.stablerpc.io/grpc/grpclog"
    "go.stablerpc.io/grpc/health"
    "go.stablerpc.io/grpc/health/grpc_health_v1"
    "go.stablerpc.io/grpc/keepalive"
    "go.stablerpc.io/grpc/mem"
    "go.stablerpc.io/grpc/metadata"
    "go.stablerpc.io/grpc/peer"
    "go.stablerpc.io/grpc/reflection"
    "go.stablerpc.io/grpc/resolver"
    "go.stablerpc.io/grpc/stats"
    "go.stablerpc.io/grpc/status"
    "go.stablerpc.io/grpc/test/bufconn"
)

is_v1x() {
    local pkg="$1"
    for v1 in "${V1X_PKGS[@]}"; do
        if [ "$pkg" = "$v1" ]; then
            return 0
        fi
    done
    return 1
}

total=0
root_incompat=0
v1x_sub_incompat=0
v0x_sub_incompat=0

v1x_incompat_files=""
v1x_details=""

for result_file in "$RESULTS_DIR"/stablerpc_*.txt; do
    [ -f "$result_file" ] || continue
    total=$((total + 1))
    base=$(basename "$result_file" .txt)

    has_v1x_incompat=false

    current_pkg=""
    in_incompat=false

    while IFS= read -r line; do
        case "$line" in
            "# "*)
                pkg="${line#\# }"
                current_pkg="$pkg"
                in_incompat=false
                ;;
            "## incompatible changes")
                in_incompat=true
                ;;
            "## "*)
                in_incompat=false
                ;;
            *)
                if $in_incompat && [ -n "$line" ] && [ -n "$current_pkg" ]; then
                    if [ "$current_pkg" = "go.stablerpc.io/grpc" ]; then
                        root_incompat=$((root_incompat + 1))
                    elif is_v1x "$current_pkg"; then
                        has_v1x_incompat=true
                        v1x_details="$v1x_details\n  $base: $current_pkg: $line"
                    fi
                fi
                ;;
        esac
    done < "$result_file"

    if $has_v1x_incompat; then
        v1x_sub_incompat=$((v1x_sub_incompat + 1))
        v1x_incompat_files="$v1x_incompat_files  $base\n"
    fi
done

echo "=== v1.x Gorelease Results ==="
echo "Results:                  $total"
echo "Root incompatible:        $root_incompat"
echo "v1.x sub incompatible:    $v1x_sub_incompat (transitions)"
echo ""

if [ $v1x_sub_incompat -gt 0 ]; then
    echo "--- v1.x Sub-Incompatible Transitions ---"
    echo -e "$v1x_incompat_files"
    echo "--- v1.x Details ---"
    echo -e "$v1x_details"
fi
