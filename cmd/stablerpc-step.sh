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

PREV_TAG="${1:?Usage: stablerpc-step.sh <prev_tag> <next_tag>}"
NEXT_TAG="${2:?Usage: stablerpc-step.sh <prev_tag> <next_tag>}"

BASE=/home/jmacdonald/src/otel/go-play
STABLERPC="$BASE/stablerpc-go"
GRPC="$BASE/grpc-go"
GOMOD_SYNTH="$BASE/gomod-synth"
PROXY_DIR=/tmp/gorelease-proxy/github.com/jmacd/stablerpc-go/@v
MODULE_PATH="github.com/jmacd/stablerpc-go"
RESULTS="$BASE/results/gorelease"

export PATH=~/go/bin:~/sdk/go1.25.7/bin:$PATH
export GONOSUMCHECK='*'
export GONOSUMDB='*'

echo "=== Step: $PREV_TAG → $NEXT_TAG ==="

# Step 1: Add prev_tag to proxy
echo "[1/6] Adding $PREV_TAG to proxy..."
mkdir -p "$PROXY_DIR"
echo "{\"Version\":\"$PREV_TAG\",\"Time\":\"2016-01-01T00:00:00Z\"}" > "$PROXY_DIR/$PREV_TAG.info"
git -C "$STABLERPC" show "$PREV_TAG:go.mod" > "$PROXY_DIR/$PREV_TAG.mod"

TMPDIR=$(mktemp -d)
git -C "$STABLERPC" archive "$PREV_TAG" | tar -C "$TMPDIR" -x
cd /tmp
go run mkmodzip.go "$MODULE_PATH" "$PREV_TAG" "$TMPDIR" >/dev/null
mv "$PREV_TAG.zip" "$PROXY_DIR/"
rm -rf "$TMPDIR"

# Update list
ls "$PROXY_DIR"/*.info | sed 's|.*/||;s|\.info||' | sort -V > "$PROXY_DIR/list"

# Step 2: Extract grpc-go at next_tag
echo "[2/6] Extracting grpc-go $NEXT_TAG..."
cd "$STABLERPC"
git rm -rf . --quiet 2>/dev/null || true
git -C "$GRPC" archive "$NEXT_TAG" | tar -x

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
sed -i "s|module stablerpc\.io/grpc|module $MODULE_PATH|" go.mod

# Step 3: Apply accumulated stability fixes
echo "[3/6] Applying stability fixes..."

# Fix A: Seal Stream interface
if grep -q 'type Stream interface' stream.go; then
  if ! grep -q 'privateStream()' stream.go; then
    sed -i '/RecvMsg(m interface{}) error/a\\tprivateStream()' stream.go
  fi
  # Add implementation on clientStream
  if ! grep -q 'func (cs \*clientStream) privateStream' stream.go; then
    sed -i '/^func (cs \*clientStream) Context/i func (cs *clientStream) privateStream() {}\n' stream.go
  fi
  # Add implementation on serverStream
  if ! grep -q 'func (ss \*serverStream) privateStream' stream.go; then
    sed -i '/^func (ss \*serverStream) Context/i func (ss *serverStream) privateStream() {}\n' stream.go
  fi
fi

# Fix B: GetServiceInfoV1 wrapper (if GetServiceInfo exists and V1 doesn't)
if grep -q 'func (s \*Server) GetServiceInfo()' server.go && ! grep -q 'GetServiceInfoV1' server.go; then
  # Find the closing brace of GetServiceInfo and add wrapper after it
  python3 -c "
import re
with open('server.go', 'r') as f:
    content = f.read()
# Find GetServiceInfo function and add V1 wrapper after it
pattern = r'(func \(s \*Server\) GetServiceInfo\(\) map\[string\]ServiceInfo \{.*?^})'
match = re.search(pattern, content, re.MULTILINE | re.DOTALL)
if match:
    wrapper = '''

// GetServiceInfoV1 returns service info as a map of pointers.
//
// Deprecated: Use GetServiceInfo instead. This method exists for
// backward compatibility with stablerpc-go v1.0.0.
func (s *Server) GetServiceInfoV1() map[string]*ServiceInfo {
	info := s.GetServiceInfo()
	ret := make(map[string]*ServiceInfo, len(info))
	for k, v := range info {
		v := v
		ret[k] = &v
	}
	return ret
}'''
    content = content[:match.end()] + wrapper + content[match.end():]
    with open('server.go', 'w') as f:
        f.write(content)
    print('  Added GetServiceInfoV1 wrapper')
else:
    print('  WARNING: Could not find GetServiceInfo to add V1 wrapper')
"
fi

# Fix C: SupportPackageIsVersion3 retention
if ! grep -q 'SupportPackageIsVersion3' rpc_util.go 2>/dev/null; then
  if grep -q 'SupportPackageIsVersion' rpc_util.go 2>/dev/null; then
    # Find first SupportPackageIsVersion and add 3 before it
    sed -i '0,/SupportPackageIsVersion[0-9]/s|// SupportPackageIsVersion|// SupportPackageIsVersion3 is referenced from generated protocol buffer files.\n// Deprecated: retained for backward compatibility.\nconst SupportPackageIsVersion3 = true\n\n// SupportPackageIsVersion|' rpc_util.go
    echo "  Retained SupportPackageIsVersion3"
  fi
fi

# Fix D: Version const → func (only if const Version exists)
if grep -q '^const Version = ' rpc_util.go 2>/dev/null; then
  VERSION_VAL=$(grep '^const Version = ' rpc_util.go | sed 's/const Version = //;s/"//g')
  sed -i "s|^const Version = .*|// Version returns the stablerpc-go module version.\nfunc Version() string { return \"$VERSION_VAL\" }|" rpc_util.go
  # Also fix grpcUA which uses Version in const expression
  sed -i 's|^const grpcUA = "grpc-go/" + Version|var grpcUA = "grpc-go/" + Version()|' rpc_util.go
  echo "  Converted Version const to func ($VERSION_VAL)"
fi

# Step 4: Build
echo "[4/6] Building..."
go mod tidy 2>&1 | tail -3
if ! go build ./... 2>&1; then
  echo "BUILD FAILED at $NEXT_TAG"
  exit 1
fi

# Step 5: Commit and tag
echo "[5/6] Committing $NEXT_TAG..."
git add -A
git commit -q -m "stablerpc-go $NEXT_TAG (from grpc-go $NEXT_TAG)

Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>"
git tag "$NEXT_TAG"

# Step 6: Run gorelease
echo "[6/6] Running gorelease $PREV_TAG → $NEXT_TAG..."
GOPATH=$(go env GOPATH)
rm -rf "$GOPATH/pkg/mod/cache/download/$MODULE_PATH"
chmod -R u+w "$GOPATH/pkg/mod/$(echo $MODULE_PATH | sed 's|/|/|')@$PREV_TAG" 2>/dev/null || true
rm -rf "$GOPATH/pkg/mod/$MODULE_PATH@$PREV_TAG" 2>/dev/null || true

RESULT=$(GOPROXY="file:///tmp/gorelease-proxy,direct" \
  gorelease -base="$PREV_TAG" -version="$NEXT_TAG" 2>&1 || true)

echo "$RESULT"
echo "$RESULT" > "$RESULTS/stablerpc_${PREV_TAG}_${NEXT_TAG}.txt"

# Check for root package incompatible changes
ROOT_INCOMPAT=$(echo "$RESULT" | sed -n "/^# $MODULE_PATH$/,/^# $MODULE_PATH\//{ /^## incompatible/,/^## compatible\|^$/p }" | grep -v '^##' | grep -v '^$' || true)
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
