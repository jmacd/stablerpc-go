#!/bin/bash
# check-results.sh — Summarize gorelease results from a replay run.
#
# Usage: bash cmd/check-results.sh [results_dir]
#   results_dir defaults to results/gorelease/

set -euo pipefail

RESULTS_DIR="${1:-results/gorelease}"

# Follow the 'latest' symlink if results are organized in iterations.
if [ -L "$RESULTS_DIR/latest" ]; then
    RESULTS_DIR="$RESULTS_DIR/latest"
fi

if [ ! -d "$RESULTS_DIR" ]; then
    echo "No results directory: $RESULTS_DIR"
    exit 1
fi

total=0
root_incompat=0
sub_incompat=0
build_errors=0
analysis_failures=0

root_incompat_files=""
build_error_files=""
analysis_failure_files=""

for f in "$RESULTS_DIR"/*.txt; do
    [ -f "$f" ] || continue
    total=$((total + 1))
    base=$(basename "$f")

    # Check for gorelease analysis failures:
    # 1. Files with "# diagnostics" but no "# go.stablerpc.io" AND no "# summary"
    # 2. Files starting with "gorelease:" error messages (raw failures)
    # 3. Files with "cannot find module" or "invalid version" errors
    if grep -q "^# diagnostics" "$f" && ! grep -q "^# go.stablerpc.io" "$f" && ! grep -q "^# summary" "$f"; then
        analysis_failures=$((analysis_failures + 1))
        analysis_failure_files="$analysis_failure_files  $base\n"
        continue
    fi
    if head -1 "$f" | grep -q "^gorelease:"; then
        analysis_failures=$((analysis_failures + 1))
        analysis_failure_files="$analysis_failure_files  $base\n"
        continue
    fi
    if grep -q "cannot find module providing package\|invalid version:" "$f" && ! grep -q "^# go.stablerpc.io" "$f"; then
        analysis_failures=$((analysis_failures + 1))
        analysis_failure_files="$analysis_failure_files  $base\n"
        continue
    fi

    # Count build errors
    if grep -q "build error" "$f"; then
        build_errors=$((build_errors + 1))
        build_error_files="$build_error_files  $base\n"
    fi

    # Count root-package incompatible changes
    in_root=false
    has_sub_incompat=false
    while IFS= read -r line; do
        case "$line" in
            "# go.stablerpc.io/grpc")
                in_root=true
                ;;
            "# go.stablerpc.io/grpc/"*)
                in_root=false
                ;;
            "# "*)
                in_root=false
                ;;
            *"incompatible changes"*)
                if $in_root; then
                    root_incompat=$((root_incompat + 1))
                    root_incompat_files="$root_incompat_files  $base\n"
                    in_root=false
                fi
                # Track sub-package incompatible per transition (not per package)
                if ! $in_root; then
                    has_sub_incompat=true
                fi
                ;;
        esac
    done < "$f"
    if $has_sub_incompat; then
        sub_incompat=$((sub_incompat + 1))
    fi
done

echo "=== Gorelease Results Summary ==="
echo "Results:             $total"
echo "Analysis failures:   $analysis_failures"
echo "Build errors:        $build_errors"
echo "Root incompatible:   $root_incompat"
echo "Sub incompatible:    $sub_incompat"
echo ""

if [ $analysis_failures -gt 0 ]; then
    echo "--- Analysis Failures ---"
    printf "$analysis_failure_files"
    echo ""
fi

if [ -n "$build_error_files" ]; then
    echo "--- Build Errors ---"
    printf "$build_error_files"
    echo ""
fi

if [ -n "$root_incompat_files" ]; then
    echo "--- Root Incompatible ---"
    printf "$root_incompat_files"
    echo ""
fi

# Exit non-zero if there are analysis failures or build errors
if [ $analysis_failures -gt 0 ] || [ $build_errors -gt 0 ]; then
    exit 1
fi
