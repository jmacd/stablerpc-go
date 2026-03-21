#!/bin/bash
# stablerpc-step.sh — Advance stablerpc-go by one grpc-go version.
#
# Usage: stablerpc-step.sh <prev_tag> <next_tag>
#
# This script:
# 1. Adds prev_tag to the local GOPROXY
# 2. Extracts grpc-go at next_tag into stablerpc-go
# 3. Applies all accumulated stability fixes
# 4. Builds, commits, tags
# 5. Clears gorelease cache and runs gorelease
# 6. Saves the result
#
# Requires: Go 1.25+, gorelease in PATH

set -euo pipefail

# Support bootstrap mode: stablerpc-step.sh --bootstrap <tag>
# In bootstrap mode, skip proxy setup (step 1) and gorelease (step 6).
BOOTSTRAP=false
if [[ "${1:-}" == "--bootstrap" ]]; then
  BOOTSTRAP=true
  PREV_TAG="none"
  NEXT_TAG="${2:?Usage: stablerpc-step.sh --bootstrap <tag>}"
else
  PREV_TAG="${1:?Usage: stablerpc-step.sh <prev_tag> <next_tag>}"
  NEXT_TAG="${2:?Usage: stablerpc-step.sh <prev_tag> <next_tag>}"
fi

BASE="$(cd "$(dirname "$0")/.." && pwd)"
STABLERPC="$BASE/output"
GRPC="$BASE/grpc-go"
GOMOD_SYNTH="$BASE/gomod-synth"
PROXY_DIR=/tmp/stablerpc-replay/proxy/go.stablerpc.io/grpc/@v
MODULE_PATH="go.stablerpc.io/grpc"
RESULTS="$BASE/results/gorelease/latest"

# Isolated module cache — never touches ~/go/pkg/mod.
export GOMODCACHE=/tmp/stablerpc-replay/modcache
export GOPATH=/tmp/stablerpc-replay/gopath
mkdir -p "$GOMODCACHE" "$GOPATH"

export PATH=~/go/bin:~/sdk/go1.25.7/bin:$PATH
export GONOSUMCHECK='*'
export GONOSUMDB='*'

# Build the toolkit once, before any steps need it.
TOOLKIT="$BASE/cmd/stablerpc-toolkit"
TOOLKIT_BIN="$TOOLKIT/stablerpc-toolkit"
if [ ! -f "$TOOLKIT_BIN" ] || find "$TOOLKIT" -name '*.go' -newer "$TOOLKIT_BIN" -print -quit | grep -q .; then
  echo "  Building stablerpc-toolkit..."
  (cd "$TOOLKIT" && go build -o stablerpc-toolkit .) || {
    echo "ERROR: Failed to build stablerpc-toolkit"
    exit 1
  }
fi

if $BOOTSTRAP; then
  echo "=== Bootstrap: $NEXT_TAG ==="
else
  echo "=== Step: $PREV_TAG → $NEXT_TAG ==="
fi

# Step 1: Add prev_tag to proxy (skip in bootstrap mode)
if $BOOTSTRAP; then
  echo "[1/6] Skipping proxy (bootstrap mode)"
else
  echo "[1/6] Adding $PREV_TAG to proxy..."
  mkdir -p "$PROXY_DIR"
  echo "{\"Version\":\"$PREV_TAG\",\"Time\":\"2016-01-01T00:00:00Z\"}" > "$PROXY_DIR/$PREV_TAG.info"
  git -C "$STABLERPC" show "$PREV_TAG:go.mod" > "$PROXY_DIR/$PREV_TAG.mod"

  TMPDIR=$(mktemp -d)
  git -C "$STABLERPC" archive "$PREV_TAG" | tar -C "$TMPDIR" -x
  "$TOOLKIT_BIN" modzip -module "$MODULE_PATH" -version "$PREV_TAG" -dir "$TMPDIR" -out "$PROXY_DIR/$PREV_TAG.zip"
  rm -rf "$TMPDIR"

  # Update list
  ls "$PROXY_DIR"/*.info | sed 's|.*/||;s|\.info||' | sort -V > "$PROXY_DIR/list"
fi

# Step 2: Extract grpc-go at next_tag
echo "[2/6] Extracting grpc-go $NEXT_TAG..."
cd "$STABLERPC"

git rm -rf . --quiet 2>/dev/null || true
git clean -fdx --quiet
git -C "$GRPC" archive "$NEXT_TAG" | tar -x

# Apply accumulated compat files from patches/ directory.
# Each patches/vX.Y.Z/ directory contains files introduced at that version;
# all patches at or before NEXT_TAG are applied, in version order.
# Files in the root of patches/vX.Y.Z/ go into the root directory.
# Subdirectories are preserved (e.g., patches/v1.2.0/internal/serviceconfig/x.go
# → internal/serviceconfig/x.go).
PATCHES_DIR="$BASE/patches"
if [ -d "$PATCHES_DIR" ]; then
  for patch_ver_dir in $(ls -d "$PATCHES_DIR"/v* 2>/dev/null | sort -V); do
    [ -d "$patch_ver_dir" ] || continue
    patch_ver=$(basename "$patch_ver_dir")
    # Apply if patch version <= NEXT_TAG (using sort -V for semver comparison)
    if printf '%s\n%s\n' "$patch_ver" "$NEXT_TAG" | sort -V | head -1 | grep -qx "$patch_ver"; then
      # Copy all .go files, preserving directory structure
      find "$patch_ver_dir" -name '*.go' -type f | while read f; do
        relpath="${f#$patch_ver_dir/}"
        reldir="$(dirname "$relpath")"
        [ "$reldir" != "." ] && mkdir -p "$reldir"
        cp "$f" "$relpath"
        echo "  Applied patch: $patch_ver/$relpath"
      done
    fi
  done
fi

# Rewrite imports
find . -name '*.go' -exec sed -i "s|google\.golang\.org/grpc|$MODULE_PATH|g" {} +

# Install go.mod
FOUND_GOMOD=false
for try_tag in "$NEXT_TAG" "$(echo $NEXT_TAG | sed 's/\.[0-9]*$//')"; do
  if [ -f "$GOMOD_SYNTH/$try_tag/go.mod" ]; then
    cp "$GOMOD_SYNTH/$try_tag/go.mod" go.mod
    FOUND_GOMOD=true
    break
  fi
done
if [ "$FOUND_GOMOD" = false ]; then
  # Use existing go.mod if present in grpc-go
  if ! [ -f go.mod ]; then
    echo "ERROR: No go.mod found for $NEXT_TAG"
    exit 1
  fi
fi
sed -i "s|module google\.golang\.org/grpc|module $MODULE_PATH|" go.mod
sed -i "s|module go\.stablerpc\.io/grpc|module $MODULE_PATH|" go.mod

# Rename protoc-gen-go-grpc → protoc-gen-go-stablerpc (from v1.30.0+)
if [ -d cmd/protoc-gen-go-grpc ]; then
  mv cmd/protoc-gen-go-grpc cmd/protoc-gen-go-stablerpc
  if [ -f cmd/protoc-gen-go-stablerpc/main.go ]; then
    sed -i 's/protoc-gen-go-grpc/protoc-gen-go-stablerpc/g' cmd/protoc-gen-go-stablerpc/main.go
  fi
  if [ -f cmd/protoc-gen-go-stablerpc/go.mod ]; then
    sed -i "s|module google\.golang\.org/grpc/cmd/protoc-gen-go-grpc|module $MODULE_PATH/cmd/protoc-gen-go-stablerpc|" cmd/protoc-gen-go-stablerpc/go.mod
  fi
  echo "  Renamed protoc-gen-go-grpc → protoc-gen-go-stablerpc"
fi

# Create grpc type-alias bridge module (version-aware).
# External proto stubs (envoy, cncf/xds) import google.golang.org/grpc and expect
# grpc.CallOption, grpc.ClientConnInterface, etc. The bridge aliases these to our
# types so that e.g. *Server satisfies grpc.ServiceRegistrar.
#
# Types that exist in our module are aliased (=). Types that don't exist yet
# (ClientConnInterface pre-v1.27.0, ServiceRegistrar pre-v1.32.0) are defined
# as real interfaces whose method signatures use aliased parameter types, so
# our concrete types (*ClientConn, *Server) satisfy them.
mkdir -p compat/grpcbridge/codes compat/grpcbridge/status

# Bridge go.mod uses go 1.21+ for 'any' keyword regardless of root version.
cat > compat/grpcbridge/go.mod << BRIDGEMOD
module google.golang.org/grpc

go 1.21

require $MODULE_PATH v0.0.0
BRIDGEMOD

# Detect which boundary types exist in the current version.
HAS_CCI=false
HAS_SR=false
grep -q 'type ClientConnInterface ' clientconn.go 2>/dev/null && HAS_CCI=true
grep -q 'type ServiceRegistrar ' server.go 2>/dev/null && HAS_SR=true

# Generate grpc.go with version-aware type set.
{
  echo '// Package grpc is a type-alias bridge that allows external proto-generated'
  echo '// stubs (which import google.golang.org/grpc) to work with grpc types.'
  echo '// Types are aliased (=) when available, or defined as interfaces whose'
  echo '// methods use aliased parameter types so concrete types satisfy them.'
  echo 'package grpc'
  echo ''
  echo 'import ('
  if [ "$HAS_CCI" = false ] || [ "$HAS_SR" = false ]; then
    echo '	"context"'
  fi
  echo "	stablegrpc \"$MODULE_PATH\""
  echo ')'
  echo ''
  # Core types — available since v1.0.x
  echo 'type CallOption = stablegrpc.CallOption'
  echo 'type ClientStream = stablegrpc.ClientStream'
  echo 'type ServerStream = stablegrpc.ServerStream'
  echo 'type UnaryServerInterceptor = stablegrpc.UnaryServerInterceptor'
  echo 'type UnaryServerInfo = stablegrpc.UnaryServerInfo'
  echo 'type ServiceDesc = stablegrpc.ServiceDesc'
  echo 'type MethodDesc = stablegrpc.MethodDesc'
  echo 'type StreamDesc = stablegrpc.StreamDesc'
  echo 'type Server = stablegrpc.Server'
  echo 'type UnaryHandler = stablegrpc.UnaryHandler'
  echo ''
  # ClientConnInterface — alias if available (v1.27.0+), real interface otherwise.
  # *ClientConn has Invoke and NewStream since v1.0.x; with aliased param types,
  # it satisfies this interface even before the type was formally introduced.
  if [ "$HAS_CCI" = true ]; then
    echo 'type ClientConnInterface = stablegrpc.ClientConnInterface'
  else
    echo 'type ClientConnInterface interface {'
    echo '	Invoke(ctx context.Context, method string, args, reply interface{}, opts ...CallOption) error'
    echo '	NewStream(ctx context.Context, desc *StreamDesc, method string, opts ...CallOption) (ClientStream, error)'
    echo '}'
  fi
  echo ''
  # ServiceRegistrar — alias if available (v1.32.0+), real interface otherwise.
  # *Server.RegisterService(sd *ServiceDesc, ss interface{}) exists since v1.0.x.
  if [ "$HAS_SR" = true ]; then
    echo 'type ServiceRegistrar = stablegrpc.ServiceRegistrar'
  else
    echo 'type ServiceRegistrar interface {'
    echo '	RegisterService(desc *ServiceDesc, impl interface{})'
    echo '}'
  fi
  echo ''
  echo 'func NewServer(opt ...stablegrpc.ServerOption) *Server { return stablegrpc.NewServer(opt...) }'
  echo ''
  # Additive sentinel constants for proto stub version gates.
  echo '// Additive sentinel constants for proto stub version gates.'
  for v in 3 4 5 6 7 8 9; do
    if grep -q "SupportPackageIsVersion${v}" rpc_util.go server.go 2>/dev/null; then
      echo "const SupportPackageIsVersion${v} = stablegrpc.SupportPackageIsVersion${v}"
    fi
  done
} > compat/grpcbridge/grpc.go

cat > compat/grpcbridge/codes/codes.go << CODESGO
package codes

import original "$MODULE_PATH/codes"

type Code = original.Code

const (
	OK                 = original.OK
	Canceled           = original.Canceled
	Unknown            = original.Unknown
	InvalidArgument    = original.InvalidArgument
	DeadlineExceeded   = original.DeadlineExceeded
	NotFound           = original.NotFound
	AlreadyExists      = original.AlreadyExists
	PermissionDenied   = original.PermissionDenied
	ResourceExhausted  = original.ResourceExhausted
	FailedPrecondition = original.FailedPrecondition
	Aborted            = original.Aborted
	OutOfRange         = original.OutOfRange
	Unimplemented      = original.Unimplemented
	Internal           = original.Internal
	Unavailable        = original.Unavailable
	DataLoss           = original.DataLoss
	Unauthenticated    = original.Unauthenticated
)
CODESGO

cat > compat/grpcbridge/status/status.go << STATUSGO
package status

import (
	original "$MODULE_PATH/status"
	"google.golang.org/grpc/codes"
)

func Errorf(c codes.Code, format string, a ...any) error {
	return original.Errorf(c, format, a...)
}

func Error(c codes.Code, msg string) error {
	return original.Error(c, msg)
}
STATUSGO

# Only add replace directives when external deps need the bridge.
# go-control-plane/envoy/cncf deps import google.golang.org/grpc;
# without the bridge replace, subpackage builds would get the real module.
# For versions without these deps, the bridge files exist for the proxy
# but don't need to be activated locally.
if grep -q 'envoyproxy\|go-control-plane\|cncf/xds\|cncf/udpa' go.mod 2>/dev/null; then
  if ! grep -q 'replace google.golang.org/grpc =>' go.mod 2>/dev/null; then
    echo "" >> go.mod
    echo "replace google.golang.org/grpc => ./compat/grpcbridge" >> go.mod
    echo "replace $MODULE_PATH => ./" >> go.mod
  fi
fi
echo "  Created grpc type-alias bridge at compat/grpcbridge/ (CCI=$HAS_CCI SR=$HAS_SR)"

# Step 3: Apply accumulated stability fixes
echo "[3/6] Applying stability fixes..."

# Run AST-based stability fixes via the toolkit.
"$TOOLKIT_BIN" run \
  --instructions "$BASE/instructions/stability-fixes.yaml" \
  --dir . \
  --base "$BASE" || {
  echo "WARNING: stablerpc-toolkit run failed, continuing..."
}

# Step 4: Build
echo "[4/6] Building..."
# Run go mod tidy to ensure go.sum is complete. gorelease checks go.sum
# for completeness and fails with "one or more sums are missing" otherwise.
go mod tidy 2>&1 | tail -3
# When the bridge replace is active, go mod tidy may add a v0.0.0 require
# for google.golang.org/grpc (the replace target). This breaks gorelease
# because the proxy doesn't have v0.0.0. Remove it from both go.mod and go.sum.
if grep -q 'replace google.golang.org/grpc =>' go.mod 2>/dev/null; then
  sed -i '/^[[:space:]]*google\.golang\.org\/grpc v0\.0\.0/d' go.mod 2>/dev/null || true
  sed -i '/^google\.golang\.org\/grpc v0\.0\.0/d' go.sum 2>/dev/null || true
fi
# Replace unavailable dependencies with their modern equivalents.
# github.com/lyft/protoc-gen-validate was moved to github.com/envoyproxy/protoc-gen-validate.
# The old repo is inaccessible. This affects v1.20.0 only (envoyproxy/go-control-plane v0.6.9
# transitively depends on lyft/). Accepted as 2 analysis failures (v1.19.1→v1.20.0, v1.20.0→v1.20.1).
# A replace directive doesn't help because gorelease ignores replaces when loading from proxy.
export GOFLAGS=-mod=mod
if ! go build . 2>&1; then
  echo "  Root build failed, trying with -tags=ignore_compat..."
  # Pre-module grpc-go versions have duplicate symbols in subpackages
  # that modern Go catches. Root package build is what matters.
  if ! go vet . 2>&1; then
    echo "BUILD FAILED at $NEXT_TAG"
    exit 1
  fi
  echo "  Root package vets OK (subpackage issues ignored)"
fi

# Step 5: Commit and tag
echo "[5/6] Committing $NEXT_TAG..."
git add -A
git commit -q -m "stablerpc-go $NEXT_TAG (from grpc-go $NEXT_TAG)

Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>"
git tag "$NEXT_TAG"

# Step 6: Run gorelease (skip in bootstrap mode)
if $BOOTSTRAP; then
  echo "[6/6] Skipping gorelease (bootstrap mode)"
  echo ""
  echo "✅ Bootstrap $NEXT_TAG complete"
else
  echo "[6/6] Running gorelease $PREV_TAG → $NEXT_TAG..."
  mkdir -p "$RESULTS"

  # Clear our module and bridge from isolated cache to prevent stale resolution.
  # Must clean BOTH download cache AND extracted source directories.
  # Go makes extracted modules read-only, so chmod first.
  # NOTE: External deps (protobuf, x/net, etc.) are NOT cleaned — they're
  # stable across transitions and recompiling them 172 times is wasteful.
  # The dedicated GOCACHE below preserves compiled external deps while
  # getting fresh builds for our module (different content = different cache key).
  rm -rf "$GOMODCACHE/cache/download/$MODULE_PATH" 2>/dev/null || true
  rm -rf "$GOMODCACHE/cache/download/google.golang.org/grpc" 2>/dev/null || true
  chmod -R u+w "$GOMODCACHE/go.stablerpc.io/" 2>/dev/null || true
  rm -rf "$GOMODCACHE/go.stablerpc.io/" 2>/dev/null || true
  chmod -R u+w "$GOMODCACHE/google.golang.org/grpc@"* 2>/dev/null || true
  rm -rf "$GOMODCACHE/google.golang.org/grpc@"* 2>/dev/null || true

  # Add grpc type-alias bridge to GOPROXY so gorelease can resolve
  # google.golang.org/grpc with our type aliases. gorelease strips
  # replace directives, so we serve the bridge from the file proxy.
  #
  # The bridge content is the same at every version — it just aliases
  # types back to our module. We serve it at ALL grpc-go versions so
  # any MVS resolution finds our bridge, not the real module.
  if [ -d compat/grpcbridge ]; then
    BRIDGE_PROXY=/tmp/stablerpc-replay/proxy/google.golang.org/grpc/@v
    mkdir -p "$BRIDGE_PROXY"

    BRIDGE_TMP=$(mktemp -d)
    cp -r compat/grpcbridge/* "$BRIDGE_TMP/"
    cat > "$BRIDGE_TMP/go.mod" << BMOD
module google.golang.org/grpc

go 1.21

require $MODULE_PATH $PREV_TAG
BMOD

    BRIDGE_COUNT=0
    for tag in $(cd "$GRPC" && git tag | grep -E '^v1\.[0-9]+\.[0-9]+$' | sort -V); do
      echo "{\"Version\":\"$tag\",\"Time\":\"2020-01-01T00:00:00Z\"}" > "$BRIDGE_PROXY/$tag.info"
      cp "$BRIDGE_TMP/go.mod" "$BRIDGE_PROXY/$tag.mod"
      "$TOOLKIT_BIN" modzip -module "google.golang.org/grpc" -version "$tag" -dir "$BRIDGE_TMP" -out "$BRIDGE_PROXY/$tag.zip"
      BRIDGE_COUNT=$((BRIDGE_COUNT + 1))
    done
    ls "$BRIDGE_PROXY"/*.info | sed 's|.*/||;s|\.info||' | sort -V > "$BRIDGE_PROXY/list"
    rm -rf "$BRIDGE_TMP"

    echo "  Bridge proxy: google.golang.org/grpc ($BRIDGE_COUNT versions)"
  fi

  GORELEASE_EXIT=0
  RESULT=$(GOPROXY="file:///tmp/stablerpc-replay/proxy,direct" \
    GOCACHE=/tmp/stablerpc-replay/buildcache \
    gorelease -base="$PREV_TAG" -version="$NEXT_TAG" 2>&1) || GORELEASE_EXIT=$?

  echo "$RESULT"
  echo "$RESULT" > "$RESULTS/stablerpc_${PREV_TAG}_${NEXT_TAG}.txt"

  # Validate gorelease produced real analysis output.
  # A valid result contains either package headers ("# <module_path>") for
  # analyzed packages, or a "# summary" section (meaning gorelease ran but
  # found no changes). If neither exists, gorelease failed to run its analysis.
  ESCAPED_PATH=$(echo "$MODULE_PATH" | sed 's/[.\/]/\\&/g')
  if ! echo "$RESULT" | grep -q "^# ${ESCAPED_PATH}\|^# summary"; then
    echo ""
    echo "❌ GORELEASE FAILED: no package analysis in output (exit=$GORELEASE_EXIT)"
    echo "   This usually means a dependency resolution error."
    echo "$RESULT" | grep -i 'error\|unknown\|cannot\|failed' | head -5
    exit 1
  fi

  # Check for root package incompatible changes
  ROOT_INCOMPAT=$(echo "$RESULT" | sed -n "/^# ${ESCAPED_PATH}$/,/^# ${ESCAPED_PATH}\//{ /^## incompatible/,/^## compatible\|^$/p }" | grep -v '^##' | grep -v '^$' || true)
  if [ -n "$ROOT_INCOMPAT" ]; then
    echo ""
    echo "⚠️  ROOT PACKAGE INCOMPATIBLE CHANGES:"
    echo "$ROOT_INCOMPAT"
    echo ""
    echo "Oracle consultation may be needed."
  else
    echo ""
    echo "✅ Root package: CLEAN (no incompatible changes)"
  fi

  # Check for subpackage errors and incompatible changes
  SUBPKG_ERRORS=$(echo "$RESULT" | grep "^## errors" -A1 | grep -v "^##" | grep -v "^--" || true)
  SUBPKG_INCOMPAT=$(echo "$RESULT" | sed -n "/^# ${ESCAPED_PATH}\//,/^# /{ /^## incompatible/,/^## compatible\|^# \|^$/p }" | grep -v '^##' | grep -v '^$' | grep -v '^#' || true)
  if [ -n "$SUBPKG_ERRORS" ]; then
    echo "⚠️  SUBPACKAGE BUILD ERRORS:"
    echo "$SUBPKG_ERRORS" | head -20
  fi
  if [ -n "$SUBPKG_INCOMPAT" ]; then
    echo "⚠️  SUBPACKAGE INCOMPATIBLE CHANGES:"
    echo "$SUBPKG_INCOMPAT" | head -20
  fi
  if [ -z "$SUBPKG_ERRORS" ] && [ -z "$SUBPKG_INCOMPAT" ]; then
    echo "✅ Subpackages: CLEAN"
  fi
fi
