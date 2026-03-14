#!/bin/bash
# detail-results.sh — Show detailed incompatible changes from gorelease results.
#
# Usage: bash cmd/detail-results.sh [results_dir]
#   results_dir defaults to results/gorelease/
#
# Shows root-package incompatible changes for each affected transition,
# and optionally sub-package details with -v flag.

set -euo pipefail

RESULTS_DIR="${1:-results/gorelease/latest}"
VERBOSE="${2:-}"

if [ ! -d "$RESULTS_DIR" ]; then
    echo "No results directory: $RESULTS_DIR"
    exit 1
fi

echo "=== Root-Package Incompatible Changes ==="
echo ""

for f in "$RESULTS_DIR"/*.txt; do
    [ -f "$f" ] || continue
    base=$(basename "$f")

    # Parse: find root package section and extract incompatible lines
    in_root=false
    found_incompat=false
    root_lines=""

    while IFS= read -r line; do
        if [ "$line" = "# go.stablerpc.io/grpc" ]; then
            in_root=true
            continue
        fi
        # Any other section header ends root
        case "$line" in
            "# go.stablerpc.io/grpc/"*|"# summary"*|"# diagnostics"*)
                in_root=false
                ;;
        esac
        if $in_root; then
            root_lines="$root_lines
$line"
        fi
    done < "$f"

    # Check if root section had incompatible changes
    if echo "$root_lines" | grep -q "## incompatible changes"; then
        echo "--- $base ---"
        in_incompat_section=false
        echo "$root_lines" | while IFS= read -r rline; do
            case "$rline" in
                "## incompatible changes")
                    in_incompat_section=true
                    echo "$rline"
                    ;;
                "## compatible changes")
                    in_incompat_section=false
                    ;;
                *)
                    if $in_incompat_section && [ -n "$rline" ]; then
                        echo "$rline"
                    fi
                    ;;
            esac
        done
        echo ""
    fi
done

if [ "$VERBOSE" = "-v" ]; then
    echo ""
    echo "=== Sub-Package Incompatible Changes ==="
    echo ""

    for f in "$RESULTS_DIR"/*.txt; do
        [ -f "$f" ] || continue
        base=$(basename "$f")

        current_pkg=""
        in_incompat=false
        has_sub_incompat=false
        sub_output=""

        while IFS= read -r line; do
            case "$line" in
                "# go.stablerpc.io/grpc/"*)
                    current_pkg="${line#\# }"
                    in_incompat=false
                    ;;
                "# go.stablerpc.io/grpc")
                    current_pkg=""
                    in_incompat=false
                    ;;
                "## incompatible changes")
                    if [ -n "$current_pkg" ]; then
                        in_incompat=true
                        sub_output="$sub_output
  $current_pkg:"
                    fi
                    ;;
                "## compatible changes"|"# "*)
                    in_incompat=false
                    ;;
                *)
                    if $in_incompat && [ -n "$line" ]; then
                        has_sub_incompat=true
                        sub_output="$sub_output
    $line"
                    fi
                    ;;
            esac
        done < "$f"

        if $has_sub_incompat; then
            echo "--- $base ---$sub_output"
            echo ""
        fi
    done
fi

echo "=== Analysis Failures ==="
echo ""
for f in "$RESULTS_DIR"/*.txt; do
    [ -f "$f" ] || continue
    base=$(basename "$f")
    if grep -q "^# diagnostics" "$f" && ! grep -q "^# go.stablerpc.io" "$f" && ! grep -q "^# summary" "$f"; then
        # Show the diagnostic message
        diag=$(grep -A1 "^# diagnostics" "$f" | tail -1)
        echo "  $base: $diag"
    fi
done
