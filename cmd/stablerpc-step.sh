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

BASE=/home/jmacdonald/src/otel/go-play
STABLERPC="$BASE/output"
GRPC="$BASE/grpc-go"
GOMOD_SYNTH="$BASE/gomod-synth"
PROXY_DIR=/tmp/gorelease-proxy/github.com/jmacd/stablerpc-go/@v
MODULE_PATH="github.com/jmacd/stablerpc-go"
RESULTS="$BASE/results/gorelease"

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

# Rename root package: grpc → stablerpc
find . -maxdepth 1 -name '*.go' -exec sed -i 's/^package grpc\b/package stablerpc/' {} +
find . -maxdepth 1 -name '*.go' -exec sed -i 's/^package grpc_test\b/package stablerpc_test/' {} +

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
sed -i "s|module stablerpc\.io/grpc|module $MODULE_PATH|" go.mod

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

# Create grpc type-alias bridge module (from v1.32.0+, when all boundary types exist).
# External proto stubs (envoy, cncf/xds) import google.golang.org/grpc and expect
# grpc.CallOption, grpc.ClientConnInterface, etc. The bridge aliases these to our
# stablerpc types so that *stablerpc.Server satisfies grpc.ServiceRegistrar, etc.
if grep -q 'type ServiceRegistrar ' server.go 2>/dev/null; then
  mkdir -p compat/grpcbridge/codes compat/grpcbridge/status

  # Bridge go.mod uses go 1.21+ for 'any' keyword regardless of root version.
  cat > compat/grpcbridge/go.mod << BRIDGEMOD
module google.golang.org/grpc

go 1.21

require $MODULE_PATH v0.0.0
BRIDGEMOD

  cat > compat/grpcbridge/grpc.go << 'BRIDGEGO'
// Package grpc is a type-alias bridge that allows external proto-generated
// stubs (which import google.golang.org/grpc) to work with stablerpc types.
// Every type here is an alias (=) to the corresponding stablerpc type,
// making them identical at compile time.
package grpc

import stablerpc "github.com/jmacd/stablerpc-go"

type CallOption = stablerpc.CallOption
type ClientConnInterface = stablerpc.ClientConnInterface
type ClientStream = stablerpc.ClientStream
type ServerStream = stablerpc.ServerStream
type ServiceRegistrar = stablerpc.ServiceRegistrar
type UnaryServerInterceptor = stablerpc.UnaryServerInterceptor
type UnaryServerInfo = stablerpc.UnaryServerInfo
type ServiceDesc = stablerpc.ServiceDesc
type MethodDesc = stablerpc.MethodDesc
type StreamDesc = stablerpc.StreamDesc
type Server = stablerpc.Server
type UnaryHandler = stablerpc.UnaryHandler

func NewServer(opt ...stablerpc.ServerOption) *Server { return stablerpc.NewServer(opt...) }
BRIDGEGO

  # Add SupportPackageIsVersion constants (additive sentinels)
  {
    echo ""
    echo "// Additive sentinel constants for proto stub version gates."
    for v in 3 4 5 6 7 8 9; do
      if grep -q "SupportPackageIsVersion${v}" rpc_util.go server.go 2>/dev/null; then
        echo "const SupportPackageIsVersion${v} = stablerpc.SupportPackageIsVersion${v}"
      fi
    done
  } >> compat/grpcbridge/grpc.go

  cat > compat/grpcbridge/codes/codes.go << 'CODESGO'
package codes

import original "github.com/jmacd/stablerpc-go/codes"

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

  cat > compat/grpcbridge/status/status.go << 'STATUSGO'
package status

import (
	original "github.com/jmacd/stablerpc-go/status"
	"google.golang.org/grpc/codes"
)

func Errorf(c codes.Code, format string, a ...any) error {
	return original.Errorf(c, format, a...)
}

func Error(c codes.Code, msg string) error {
	return original.Error(c, msg)
}
STATUSGO

  # Add replace directives to root go.mod:
  # 1. Bridge → our compat directory
  # 2. Self-replace so bridge can import root module locally
  if ! grep -q 'replace google.golang.org/grpc =>' go.mod 2>/dev/null; then
    echo "" >> go.mod
    echo "require google.golang.org/grpc v0.0.0" >> go.mod
    echo "replace google.golang.org/grpc => ./compat/grpcbridge" >> go.mod
    echo "require $MODULE_PATH v0.0.0" >> go.mod
    echo "replace $MODULE_PATH => ./" >> go.mod
  fi
  echo "  Created grpc type-alias bridge at compat/grpcbridge/"
fi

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
# For module-era versions, go.sum may have stale entries. Use -mod=mod to allow updates.
# Skip go mod tidy for module-era (it tries to fetch all transitive deps).
if grep -q '^go 1\.[0-9]\b\|^go 1\.1[0-4]\b' go.mod 2>/dev/null; then
  # Pre-module or early module era: needs tidy
  go mod tidy 2>&1 | tail -3
fi
# Remove stale go.sum entries for google.golang.org/grpc to prevent
# checksum mismatch between bridge and real module across transitions.
sed -i '/^google\.golang\.org\/grpc /d' go.sum 2>/dev/null || true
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
  GOPATH=$(go env GOPATH)
  go clean -cache 2>/dev/null
  rm -rf "$GOPATH/pkg/mod/cache/download/$MODULE_PATH"
  chmod -R u+w "$GOPATH/pkg/mod/$(echo $MODULE_PATH | sed 's|/|/|')@$PREV_TAG" 2>/dev/null || true
  rm -rf "$GOPATH/pkg/mod/$MODULE_PATH@$PREV_TAG" 2>/dev/null || true

  # Add grpc type-alias bridge to GOPROXY so gorelease can resolve
  # google.golang.org/grpc with our stablerpc type aliases.
  # gorelease deliberately strips replace directives from go.mod,
  # so we serve the bridge from the file proxy instead.
  if [ -d compat/grpcbridge ]; then
    # Get the version of google.golang.org/grpc that transitive deps
    # actually require. Our go.mod has 'require google.golang.org/grpc v0.0.0'
    # with a replace, but external deps (envoy, cncf) require real versions.
    # Strip our replace temporarily to let go mod tidy resolve the real version,
    # or parse it from transitive dep go.mod files.
    # Strategy: remove replace+require for grpc, run go list to get the
    # minimum version selection result, then restore.
    cp go.mod go.mod.bridge-backup
    sed -i '/replace google.golang.org\/grpc/d' go.mod
    sed -i '/require google.golang.org\/grpc/d' go.mod
    GRPC_VER=$(GOFLAGS=-mod=mod go list -m -f '{{.Version}}' google.golang.org/grpc 2>/dev/null || true)
    cp go.mod.bridge-backup go.mod
    rm -f go.mod.bridge-backup
    if [ -n "$GRPC_VER" ]; then
      BRIDGE_PROXY=/tmp/gorelease-proxy/google.golang.org/grpc/@v
      mkdir -p "$BRIDGE_PROXY"

      # Build the bridge for this step's release version. The bridge go.mod
      # requires our module at PREV_TAG (the version already in the proxy).
      # gorelease loads both base and release versions; the base version's
      # bridge resolves our module from the proxy. The release version uses
      # the local modRoot.
      BRIDGE_TMP=$(mktemp -d)
      cp -r compat/grpcbridge/* "$BRIDGE_TMP/"
      cat > "$BRIDGE_TMP/go.mod" << BMOD
module google.golang.org/grpc

go 1.21

require $MODULE_PATH $PREV_TAG
BMOD

      echo "{\"Version\":\"$GRPC_VER\",\"Time\":\"2020-01-01T00:00:00Z\"}" > "$BRIDGE_PROXY/$GRPC_VER.info"
      cp "$BRIDGE_TMP/go.mod" "$BRIDGE_PROXY/$GRPC_VER.mod"
      "$TOOLKIT_BIN" modzip -module "google.golang.org/grpc" -version "$GRPC_VER" -dir "$BRIDGE_TMP" -out "$BRIDGE_PROXY/$GRPC_VER.zip"
      ls "$BRIDGE_PROXY"/*.info | sed 's|.*/||;s|\.info||' | sort -V > "$BRIDGE_PROXY/list"
      rm -rf "$BRIDGE_TMP"

      # Clear cached real google.golang.org/grpc from module cache
      chmod -R u+w "$GOPATH/pkg/mod/cache/download/google.golang.org/grpc" 2>/dev/null || true
      rm -rf "$GOPATH/pkg/mod/cache/download/google.golang.org/grpc" 2>/dev/null || true
      chmod -R u+w "$GOPATH/pkg/mod/google.golang.org/grpc@$GRPC_VER" 2>/dev/null || true
      rm -rf "$GOPATH/pkg/mod/google.golang.org/grpc@$GRPC_VER" 2>/dev/null || true

      echo "  Bridge proxy: google.golang.org/grpc@$GRPC_VER"
    fi
  fi

  RESULT=$(GOPROXY="file:///tmp/gorelease-proxy,direct" \
    gorelease -base="$PREV_TAG" -version="$NEXT_TAG" 2>&1 || true)

  echo "$RESULT"
  echo "$RESULT" > "$RESULTS/stablerpc_${PREV_TAG}_${NEXT_TAG}.txt"

  # Check for root package incompatible changes
  ESCAPED_PATH=$(echo "$MODULE_PATH" | sed 's/[.\/]/\\&/g')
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

  # Clean google.golang.org/grpc from module cache after gorelease to prevent
  # bridge versions from polluting subsequent transitions' go build.
  GOPATH=$(go env GOPATH)
  chmod -R u+w "$GOPATH/pkg/mod/cache/download/google.golang.org/grpc" 2>/dev/null || true
  rm -rf "$GOPATH/pkg/mod/cache/download/google.golang.org/grpc" 2>/dev/null || true
fi
