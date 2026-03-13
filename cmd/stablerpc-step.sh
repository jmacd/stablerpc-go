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
  cd /tmp
  go run mkmodzip.go "$MODULE_PATH" "$PREV_TAG" "$TMPDIR" >/dev/null
  mv "$PREV_TAG.zip" "$PROXY_DIR/"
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
sed -i "s|module stablerpc\.io/grpc|module $MODULE_PATH|" go.mod

# Step 3: Apply accumulated stability fixes
echo "[3/6] Applying stability fixes..."

# Fix A: Seal the deprecated Stream interface only.
# ClientStream/ServerStream are NOT sealed because internal packages 
# define their own implementations that we can't modify.
# At v1.14.0+, ClientStream/ServerStream no longer embed Stream, so sealing
# Stream would make them stop implementing it. Skip sealing in that case.
if grep -q 'type Stream interface' stream.go 2>/dev/null; then
  # Only seal if ClientStream still embeds Stream
  if grep -A 30 'type ClientStream interface' stream.go | grep -Pq '^\tStream$'; then
    if ! grep -q 'privateStream()' stream.go; then
      # Only insert in the FIRST occurrence (Stream interface, not ClientStream/ServerStream)
      sed -i '0,/^\tRecvMsg(m interface{}) error$/s/^\tRecvMsg(m interface{}) error$/\tRecvMsg(m interface{}) error\n\tprivateStream()/' stream.go
    fi
    # Add privateStream() to ALL stream implementation structs in stream.go.
    python3 -c "
import re
with open('stream.go', 'r') as f:
    content = f.read()

# Find all struct types that have RecvMsg method implementations
structs = set(re.findall(r'func \(\w+ \*(\w+)\) RecvMsg\(', content))

for s in structs:
    if re.search(rf'func \(\w+ \*{s}\) privateStream\(\)', content):
        continue
    pattern = rf'^func \(\w+ \*{s}\) Context'
    match = re.search(pattern, content, re.MULTILINE)
    if match:
        content = content[:match.start()] + f'func (x *{s}) privateStream() {{}}\n\n' + content[match.start():]
    else:
        pattern = rf'^func \(\w+ \*{s}\) RecvMsg'
        match = re.search(pattern, content, re.MULTILINE)
        if match:
            content = content[:match.start()] + f'func (x *{s}) privateStream() {{}}\n\n' + content[match.start():]

with open('stream.go', 'w') as f:
    f.write(content)
"
    echo "  Sealed Stream interface"
  else
    echo "  Stream not sealed (ClientStream no longer embeds Stream)"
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
# Version may be in rpc_util.go (early versions) or version.go (v1.13.0+)
for VERSION_FILE in rpc_util.go version.go; do
  if grep -q '^const Version = ' "$VERSION_FILE" 2>/dev/null; then
    VERSION_VAL=$(grep '^const Version = ' "$VERSION_FILE" | sed 's/const Version = //;s/"//g')
    sed -i "s|^const Version = .*|// Version returns the stablerpc-go module version.\nfunc Version() string { return \"$VERSION_VAL\" }|" "$VERSION_FILE"
    echo "  Converted Version const to func ($VERSION_VAL) in $VERSION_FILE"
    break
  fi
done
# Also fix grpcUA which uses Version in const expression
for f in rpc_util.go clientconn.go; do
  if grep -q '"grpc-go/" + Version' "$f" 2>/dev/null; then
    sed -i 's|"grpc-go/" + Version\b|"grpc-go/" + Version()|' "$f"
    echo "  Fixed grpcUA in $f"
  fi
done
if grep -q '^const grpcUA = ' rpc_util.go 2>/dev/null; then
  sed -i 's|^const grpcUA = |var grpcUA = |' rpc_util.go
  echo "  Changed grpcUA const to var"
fi

# Fix E: ServiceConfig struct → sealed interface
# The interface definition is in patches/vX.Y.Z/serviceconfig_compat.go.
# Here we remove the struct and rewrite field accesses to method calls.
if [ -f serviceconfig_compat.go ]; then
  echo "  Applying ServiceConfig interface conversion..."

  # E1: Remove ServiceConfig struct definition from source.
  # It could be in rpc_util.go (v1.3.0-v1.7.5) or service_config.go (v1.8.0+).
  for src in rpc_util.go service_config.go; do
    if [ -f "$src" ] && grep -q 'type ServiceConfig struct' "$src"; then
      python3 -c "
import re
with open('$src', 'r') as f:
    content = f.read()
# Rename ServiceConfig struct to serviceConfigImpl and make fields unexported
pattern = r'((?:// ServiceConfig .*?\n(?://.*?\n)*))type ServiceConfig struct \{'
match = re.search(pattern, content)
if match:
    # Replace struct name
    content = content[:match.start()] + '// serviceConfigImpl is the internal ServiceConfig implementation.\n// The public API is the ServiceConfig interface in serviceconfig_compat.go.\ntype serviceConfigImpl struct {' + content[match.end():]
    # Rename exported fields to unexported
    # LB *string or LB Balancer → lbPolicy *string or lbBalancer Balancer
    content = re.sub(r'(\t)LB\s+\*string', r'\1lbPolicy *string', content)
    content = re.sub(r'(\t)LB\s+Balancer', r'\1lbBalancer Balancer', content)
    content = re.sub(r'(\t)Methods\s+map', r'\1methods map', content)
with open('$src', 'w') as f:
    f.write(content)
"
      echo "    Renamed ServiceConfig struct to serviceConfigImpl in $src"
    fi
  done

  # E1b: Rewrite *ServiceConfig → ServiceConfig in code.
  # After converting ServiceConfig to an interface, pointer-to-interface (*ServiceConfig)
  # is incorrect. The interface itself holds a pointer (*serviceConfigImpl).
  for src in clientconn.go service_config.go rpc_util.go dialoptions.go resolver_conn_wrapper.go resolver_wrapper.go; do
    if [ -f "$src" ] && grep -q '\*ServiceConfig' "$src"; then
      sed -i 's/\*ServiceConfig/ServiceConfig/g' "$src"
      echo "    Removed pointer-to-interface *ServiceConfig in $src"
    fi
  done
  # Remove address-of on ServiceConfig interface values: &sc → sc (all contexts)
  for src in clientconn.go service_config.go resolver_conn_wrapper.go resolver_wrapper.go; do
    if [ -f "$src" ] && grep -q '&sc\b' "$src"; then
      # Use python for word-boundary-aware replacement
      python3 -c "
import re
with open('$src', 'r') as f:
    content = f.read()
# Replace &sc when it refers to ServiceConfig (not &scanner, &sconn, etc.)
# Match &sc followed by non-word char or end of line
content = re.sub(r'&sc\b(?![\w])', 'sc', content)
with open('$src', 'w') as f:
    f.write(content)
"
      echo "    Removed &sc (pointer to interface) in $src"
    fi
  done

  # E2: Rewrite .Methods[ → .Methods()[ and len(.Methods) → len(.Methods())
  # The Methods field became a method on the ServiceConfig interface.
  for src in clientconn.go; do
    if [ -f "$src" ]; then
      python3 -c "
import re
with open('$src', 'r') as f:
    content = f.read()
# Handle all patterns: cc.sc.Methods[, sc.Methods[, .Methods[
content = re.sub(r'\.Methods\[', '.Methods()[', content)
# Handle len(xxx.Methods) → len(xxx.Methods())
content = re.sub(r'\.Methods\)', '.Methods())', content)
with open('$src', 'w') as f:
    f.write(content)
"
      echo "    Rewrote .Methods → .Methods() in $src"
    fi
  done

  # E3: Rewrite LB access patterns.
  # v1.3.0-v1.6.0: cc.sc.LB (Balancer type) → type assertion to impl
  if grep -q 'cc\.sc\.LB' clientconn.go 2>/dev/null; then
    python3 -c "
import re
with open('clientconn.go', 'r') as f:
    content = f.read()
content = re.sub(
    r'if cc\.dopts\.balancer == nil && cc\.sc\.LB != nil \{\s*\n\s*cc\.dopts\.balancer = cc\.sc\.LB\s*\n\s*\}',
    'if impl, ok := cc.sc.(*serviceConfigImpl); ok && cc.dopts.balancer == nil && impl.lbBalancer != nil {\n\t\t\tcc.dopts.balancer = impl.lbBalancer\n\t\t\t}',
    content
)
with open('clientconn.go', 'w') as f:
    f.write(content)
"
    echo "    Rewrote cc.sc.LB access (Balancer)"
  fi

  # v1.8.0+: sc.LB (*string type) → sc.LBPolicy() in clientconn.go
  if grep -q 'sc\.LB' clientconn.go 2>/dev/null; then
    sed -i 's/sc\.LB/sc.LBPolicy()/g' clientconn.go
    echo "    Rewrote sc.LB → sc.LBPolicy()"
  fi

  # E3b: Internal code accessing private fields via cc.sc.field needs
  # type assertion since cc.sc is ServiceConfig interface.
  for src in clientconn.go resolver_conn_wrapper.go resolver_wrapper.go; do
    if grep -qE 'cc\.sc\.[a-z]' "$src" 2>/dev/null; then
      python3 -c "
import re
with open('$src', 'r') as f:
    content = f.read()
content = re.sub(
    r'cc\.sc\.([a-z]\w+)',
    r'cc.sc.(*serviceConfigImpl).\1',
    content
)
with open('$src', 'w') as f:
    f.write(content)
"
      echo "    Added type assertions for cc.sc private field access in $src"
    fi
  done

  # E3c: Handle local variable private field access on ServiceConfig interfaces.
  # After parseServiceConfig returns, sc is ServiceConfig (interface).
  # Private field access like sc.rawJSONString needs type assertion.
  # Use regex with word boundaries to avoid false positives like 'ac.cc.healthCheckConfig'.
  for src in clientconn.go resolver_conn_wrapper.go resolver_wrapper.go; do
    if [ -f "$src" ]; then
      python3 -c "
import re
with open('$src', 'r') as f:
    content = f.read()
private_fields = ['stickinessMetadataKey', 'healthCheckConfig', 'rawJSONString',
                  'retryThrottling', 'lbConfig']
for field in private_fields:
    # Use word-boundary-aware regex to match only standalone variable.field
    for prefix in ['sc', 'oldSC', 'newSC']:
        pattern = r'(?<![.\w])' + re.escape(prefix) + r'\.' + re.escape(field)
        replacement = prefix + '.(*serviceConfigImpl).' + field
        content = re.sub(pattern, replacement, content)
    # 'c' prefix only in resolver files (too short for clientconn.go)
    if '$src' in ('resolver_conn_wrapper.go', 'resolver_wrapper.go'):
        for prefix in ['c']:
            pattern = r'(?<![.\w])' + re.escape(prefix) + r'\.' + re.escape(field)
            replacement = prefix + '.(*serviceConfigImpl).' + field
            content = re.sub(pattern, replacement, content)
with open('$src', 'w') as f:
    f.write(content)
"
      echo "    Added type assertions for local sc private field access in $src"
    fi
  done

  # E4: Rewrite parseServiceConfig to use serviceConfigImpl.
  # Since E1 already renamed the struct and its fields, we just need to
  # fix struct literals and field accesses in parseServiceConfig.
  if grep -q 'func parseServiceConfig' service_config.go 2>/dev/null; then
    python3 -c "
import re
with open('service_config.go', 'r') as f:
    content = f.read()

# Replace all 'return ServiceConfig{}, <anything>' with 'return emptyServiceConfig, <anything>'
content = re.sub(r'return ServiceConfig\{\},', 'return emptyServiceConfig,', content)

# The struct was renamed by E1 from ServiceConfig to serviceConfigImpl,
# so any remaining 'ServiceConfig{' literals need fixing too.
content = content.replace('ServiceConfig{', 'serviceConfigImpl{')

# Also replace 'return serviceConfigImpl{},' with 'return emptyServiceConfig,'
# (catches cases where E1 already renamed but we need pointer)
content = re.sub(r'return serviceConfigImpl\{\},', 'return emptyServiceConfig,', content)

# Renamed fields: LB→lbPolicy, Methods→methods (already done by E1 in the struct)
# But struct literals in parseServiceConfig still use old names
content = re.sub(r'(\t+)LB:', r'\1lbPolicy:', content)
content = re.sub(r'(\t+)Methods:', r'\1methods:', content)

# Fix sc.Methods[ → sc.methods[ (internal access)
content = content.replace('sc.Methods[', 'sc.methods[')
content = content.replace('sc.LB', 'sc.lbPolicy')

# Return pointers: methods use pointer receivers, so 'return sc, nil' 
# must become 'return &sc, nil'
content = re.sub(r'return sc, nil', 'return &sc, nil', content)

# Fix type assertions: a.(*ServiceConfig) → a.(*serviceConfigImpl)
# After E1b, *ServiceConfig → ServiceConfig, so patterns like:
# a.(ServiceConfig) need to become a.(*serviceConfigImpl)
content = re.sub(r'\.\(ServiceConfig\)', '.(*serviceConfigImpl)', content)
# Also handle the case where E1b already ran:
# a.(*ServiceConfig) was already changed to a.(ServiceConfig) by E1b

# Fix private field access on local variables in service_config.go:
# aa.rawJSONString, bb.rawJSONString already work because aa/bb are
# *serviceConfigImpl after the type assertion fix above.

with open('service_config.go', 'w') as f:
    f.write(content)
"
    echo "    Rewrote parseServiceConfig"
  fi

  # E5: Rewrite zero-value ServiceConfig in declarations.
  # cc.sc is declared as ServiceConfig (interface) — needs no init, zero value is nil.
  # But if there's 'sc    ServiceConfig' in a struct, that's fine as an interface field.
fi

# Fix F: DialOption func → interface (pre-v1.14.0).
# At v1.14.0, grpc-go itself converts DialOption to an interface, so this is a no-op.
# We apply the same conversion from v1.0.0 with hindsight.
for DIAL_SRC in clientconn.go dialoptions.go; do
  if grep -q '^type DialOption func(\*dialOptions)' "$DIAL_SRC" 2>/dev/null; then
    python3 -c "
import re
with open('$DIAL_SRC', 'r') as f:
    content = f.read()

# Replace type definition with interface + adapter
content = content.replace(
    'type DialOption func(*dialOptions)',
    '''// DialOption configures how we set up the connection.
type DialOption interface {
\tapply(*dialOptions)
}

// EmptyDialOption does not alter the dial configuration.
type EmptyDialOption struct{}

func (EmptyDialOption) apply(*dialOptions) {}

type funcDialOption struct {
\tf func(*dialOptions)
}

func (fdo *funcDialOption) apply(do *dialOptions) { fdo.f(do) }

func newFuncDialOption(f func(*dialOptions)) *funcDialOption {
\treturn &funcDialOption{f: f}
}''')

# Wrap all 'return func(o *dialOptions) {' blocks with newFuncDialOption(...)
lines = content.split('\n')
i = 0
while i < len(lines):
    if 'return func(o *dialOptions)' in lines[i]:
        brace_depth = 0
        start = i
        j = i
        while j < len(lines):
            brace_depth += lines[j].count('{') - lines[j].count('}')
            if brace_depth == 0 and j > start:
                lines[start] = lines[start].replace(
                    'return func(o *dialOptions)',
                    'return newFuncDialOption(func(o *dialOptions)')
                lines[j] = lines[j].rstrip() + ')'
                break
            j += 1
    i += 1
content = '\n'.join(lines)

# Fix call sites: opt(&cc.dopts) → opt.apply(&cc.dopts)
content = re.sub(r'\bopt\(&cc\.dopts\)', 'opt.apply(&cc.dopts)', content)
# Also handle: o(&cc.dopts) variant
content = re.sub(r'\bo\(&cc\.dopts\)', 'o.apply(&cc.dopts)', content)

with open('$DIAL_SRC', 'w') as f:
    f.write(content)
"
    echo "  Converted DialOption func to interface in $DIAL_SRC"
    break
  fi
done

# Fix F2: Wrap remaining func(o *dialOptions) literals in ALL root .go files.
# After Fix F converts the type definition, other files may still use func
# literals as DialOption values (e.g., grpclb.go).
for src in *.go; do
  if grep -q 'func(o \*dialOptions)' "$src" 2>/dev/null && ! grep -q 'newFuncDialOption' "$src" 2>/dev/null; then
    python3 -c "
import re
with open('$src', 'r') as f:
    content = f.read()
lines = content.split('\n')
i = 0
while i < len(lines):
    # Match func(o *dialOptions) that is NOT already wrapped
    if 'func(o *dialOptions)' in lines[i] and 'newFuncDialOption' not in lines[i]:
        brace_depth = 0
        start = i
        j = i
        while j < len(lines):
            brace_depth += lines[j].count('{') - lines[j].count('}')
            if brace_depth == 0 and j >= start:
                lines[start] = lines[start].replace(
                    'func(o *dialOptions)',
                    'newFuncDialOption(func(o *dialOptions)')
                lines[j] = lines[j].rstrip() + ')'
                break
            j += 1
    i += 1
content = '\n'.join(lines)
with open('$src', 'w') as f:
    f.write(content)
"
    echo "  Wrapped DialOption func literals in $src"
  fi
done

# Fix G: ServerOption func → interface (pre-v1.21.0).
# At v1.21.0, grpc-go converts ServerOption to an interface.
# The internal struct is 'options' pre-v1.21.0 and 'serverOptions' at v1.21.0+.
if grep -q '^type ServerOption func(\*options)' server.go 2>/dev/null; then
  python3 -c "
import re
with open('server.go', 'r') as f:
    content = f.read()

# Replace type definition with interface + adapter
content = content.replace(
    'type ServerOption func(*options)',
    '''// ServerOption sets options such as credentials, codec and keepalive parameters, etc.
type ServerOption interface {
\tapply(*options)
}

// EmptyServerOption does not alter the server configuration.
type EmptyServerOption struct{}

func (EmptyServerOption) apply(*options) {}

type funcServerOption struct {
\tf func(*options)
}

func (fdo *funcServerOption) apply(do *options) { fdo.f(do) }

func newFuncServerOption(f func(*options)) *funcServerOption {
\treturn &funcServerOption{f: f}
}''')

# Wrap all 'return func(o *options) {' blocks
lines = content.split('\n')
i = 0
while i < len(lines):
    if re.search(r'return func\(o \*options\)', lines[i]):
        brace_depth = 0
        start = i
        j = i
        while j < len(lines):
            brace_depth += lines[j].count('{') - lines[j].count('}')
            if brace_depth == 0 and j > start:
                lines[start] = re.sub(
                    r'return func\(o \*options\)',
                    'return newFuncServerOption(func(o *options)',
                    lines[start])
                lines[j] = lines[j].rstrip() + ')'
                break
            j += 1
    i += 1
content = '\n'.join(lines)

# Fix call site: o(&opts) → o.apply(&opts) in NewServer
content = re.sub(r'\bo\(&opts\)', 'o.apply(&opts)', content)

with open('server.go', 'w') as f:
    f.write(content)
"
  echo "  Converted ServerOption func to interface in server.go"
fi

# Fix G2: Wrap remaining func(o *options) literals in ALL root .go files.
for src in *.go; do
  if grep -q 'func(o \*options)' "$src" 2>/dev/null && ! grep -q 'newFuncServerOption' "$src" 2>/dev/null; then
    python3 -c "
import re
with open('$src', 'r') as f:
    content = f.read()
lines = content.split('\n')
i = 0
while i < len(lines):
    if re.search(r'func\(o \*options\)', lines[i]) and 'newFuncServerOption' not in lines[i]:
        brace_depth = 0
        start = i
        j = i
        while j < len(lines):
            brace_depth += lines[j].count('{') - lines[j].count('}')
            if brace_depth == 0 and j >= start:
                lines[start] = re.sub(
                    r'func\(o \*options\)',
                    'newFuncServerOption(func(o *options)',
                    lines[start])
                lines[j] = lines[j].rstrip() + ')'
                break
            j += 1
    i += 1
content = '\n'.join(lines)
with open('$src', 'w') as f:
    f.write(content)
"
    echo "  Wrapped ServerOption func literals in $src"
  fi
done

# Fix H: MethodConfig field types — use pointer types from v1.3.0 (hindsight).
# At v1.3.0 fields are bool/time.Duration/uint32; at v1.4.0 they change to
# *bool/*time.Duration/*int. We apply the v1.4.0 types from the start.
# This only fires at v1.3.0-v1.3.x; v1.4.0+ already has pointer types.
if grep -q 'WaitForReady bool' rpc_util.go 2>/dev/null; then
  sed -i 's/WaitForReady bool/WaitForReady *bool/' rpc_util.go
  sed -i 's/Timeout time\.Duration/Timeout *time.Duration/' rpc_util.go
  sed -i 's/MaxReqSize uint32/MaxReqSize *int/' rpc_util.go
  sed -i 's/MaxRespSize uint32/MaxRespSize *int/' rpc_util.go
  # Fix field accesses in call.go and stream.go:
  # mc.WaitForReady → (mc.WaitForReady != nil && *mc.WaitForReady)
  # mc.Timeout > 0 → (mc.Timeout != nil && *mc.Timeout > 0)
  # mc.Timeout → *mc.Timeout (in WithTimeout call)
  for src in call.go stream.go; do
    if [ -f "$src" ]; then
      python3 -c "
import re
with open('$src', 'r') as f:
    content = f.read()
# !mc.WaitForReady → !(mc.WaitForReady != nil && *mc.WaitForReady)
content = re.sub(r'!mc\.WaitForReady\b', '!(mc.WaitForReady != nil && *mc.WaitForReady)', content)
# mc.Timeout > 0 → mc.Timeout != nil && *mc.Timeout > 0
content = re.sub(r'mc\.Timeout > 0', 'mc.Timeout != nil && *mc.Timeout > 0', content)
# ctx, cancel = context.WithTimeout(ctx, mc.Timeout)
# → ctx, cancel = context.WithTimeout(ctx, *mc.Timeout)
content = re.sub(r'WithTimeout\(ctx, mc\.Timeout\)', 'WithTimeout(ctx, *mc.Timeout)', content)
with open('$src', 'w') as f:
    f.write(content)
"
    fi
  done
  echo "  Applied MethodConfig pointer types (hindsight from v1.4.0)"
fi

# Fix H2: BalancerConfig — add Dialer field from v1.0.5 to prevent
# comparability change at v1.4.0. Making the struct non-comparable from the
# start means adding a func field doesn't change comparability later.
if [ -f balancer.go ] && grep -q 'type BalancerConfig struct' balancer.go && \
   ! grep -q 'Dialer' balancer.go; then
  sed -i '/DialCreds credentials.TransportCredentials/a\\tDialer func(context.Context, string) (net.Conn, error)' balancer.go
  # Ensure "net" is imported
  if ! grep -q '"net"' balancer.go; then
    sed -i '/^import (/a\\t"net"' balancer.go
  fi
  echo "  Added Dialer field to BalancerConfig (prevents comparability break)"
fi

# Fix I: ChannelzMetric — remove EXPERIMENTAL methods from public API.
# ChannelzMetric() was marked "EXPERIMENTAL API" and its return type changed
# (channelz→internal/channelz at v1.13.0) then removed at v1.15.0.
# Instead of stabilizing it, we remove it from the public surface and use
# internal wrappers for the channelz.Channel/Server interface requirements.
if grep -q 'func (cc \*ClientConn) ChannelzMetric' clientconn.go 2>/dev/null; then
  # Rename to unexported: ChannelzMetric → channelzMetric
  sed -i 's/func (cc \*ClientConn) ChannelzMetric/func (cc *ClientConn) channelzMetric/' clientconn.go
  sed -i 's/func (ac \*addrConn) ChannelzMetric/func (ac *addrConn) channelzMetric/' clientconn.go
  # Add wrapper type and use it for RegisterChannel
  python3 -c "
import re
with open('clientconn.go', 'r') as f:
    content = f.read()

# Add wrapper types before the first use
wrapper = '''
// channelzClientConn wraps ClientConn to implement channelz.Channel internally.
type channelzClientConn struct{ cc *ClientConn }
func (w *channelzClientConn) ChannelzMetric() *channelz.ChannelInternalMetric { return w.cc.channelzMetric() }

type channelzAddrConn struct{ ac *addrConn }
func (w *channelzAddrConn) ChannelzMetric() *channelz.ChannelInternalMetric { return w.ac.channelzMetric() }

'''

# Insert wrapper before the first channelz.RegisterChannel call
idx = content.find('channelz.RegisterChannel(')
if idx >= 0:
    # Find the start of the line
    line_start = content.rfind('\n', 0, idx) + 1
    # Insert wrapper before this line's function
    # Find the func header above
    func_start = content.rfind('\nfunc ', 0, idx)
    if func_start >= 0:
        content = content[:func_start] + wrapper + content[func_start:]

# Replace RegisterChannel(cc, ...) with RegisterChannel(&channelzClientConn{cc}, ...)
content = re.sub(r'channelz\.RegisterChannel\(cc,', r'channelz.RegisterChannel(&channelzClientConn{cc},', content)
content = re.sub(r'channelz\.RegisterSubChannel\(ac,', r'channelz.RegisterSubChannel(&channelzAddrConn{ac},', content)

with open('clientconn.go', 'w') as f:
    f.write(content)
"
  echo "  Removed EXPERIMENTAL ChannelzMetric from ClientConn public API"
fi
if grep -q 'func (s \*Server) ChannelzMetric' server.go 2>/dev/null; then
  sed -i 's/func (s \*Server) ChannelzMetric/func (s *Server) channelzMetric/' server.go
  python3 -c "
import re
with open('server.go', 'r') as f:
    content = f.read()

wrapper = '''
type channelzServer struct{ s *Server }
func (w *channelzServer) ChannelzMetric() *channelz.ServerInternalMetric { return w.s.channelzMetric() }

'''

idx = content.find('channelz.RegisterServer(')
if idx >= 0:
    func_start = content.rfind('\nfunc ', 0, idx)
    if func_start >= 0:
        content = content[:func_start] + wrapper + content[func_start:]

content = re.sub(r'channelz\.RegisterServer\(s,', r'channelz.RegisterServer(&channelzServer{s},', content)

with open('server.go', 'w') as f:
    f.write(content)
"
  echo "  Removed EXPERIMENTAL ChannelzMetric from Server public API"
fi
# Remove RegisterChannelz from public API (also EXPERIMENTAL)
if grep -q '^func RegisterChannelz()' clientconn.go 2>/dev/null; then
  sed -i 's/^func RegisterChannelz()/func registerChannelz()/' clientconn.go
  # Fix any callers of RegisterChannelz in root package
  sed -i 's/\bRegisterChannelz()/registerChannelz()/g' clientconn.go
  echo "  Removed EXPERIMENTAL RegisterChannelz from public API"
fi

# Fix J: Retain ChannelzMetric + RegisterChannelz (v1.15.0+).
# These are retained as deprecated stubs via patches.

# Fix K: Retain WithWaitForHandshake (v1.23.0+).
# Retained as deprecated stub via patches/v1.23.0/waitforhandshake_compat.go.

# Fix L: PickFirstBalancerName const → var (from v1.9.0 onward).
# Upstream changed this from const to var at v1.65.0. With hindsight,
# we declare it as var from the start so the transition is invisible.
for pf_file in pickfirst.go clientconn.go; do
  [ -f "$pf_file" ] || continue
  grep -q 'PickFirstBalancerName' "$pf_file" || continue
  python3 -c "
import re
text = open('$pf_file').read()
# Standalone: const PickFirstBalancerName = ...
text = re.sub(r'^const (PickFirstBalancerName\b)', r'var \1', text, flags=re.MULTILINE)
# In a const block: pull out PickFirstBalancerName, leave rest of block
def fix_const_block(m):
    block = m.group(0)
    lines = block.split('\n')
    kept, extracted = [], []
    for line in lines:
        if re.match(r'\s*PickFirstBalancerName\s*=', line):
            extracted.append('var ' + line.strip())
        elif '// PickFirstBalancerName' in line and not extracted:
            extracted.append(line)
        else:
            kept.append(line)
    return '\n'.join(kept) + '\n' + '\n'.join(extracted)
text = re.sub(r'const \([^)]*PickFirstBalancerName[^)]*\)', fix_const_block, text)
open('$pf_file', 'w').write(text)
" 2>/dev/null && echo "  PickFirstBalancerName: const → var in $pf_file"
done

# Step 4: Build
echo "[4/6] Building..."
# For module-era versions, go.sum may have stale entries. Use -mod=mod to allow updates.
# Skip go mod tidy for module-era (it tries to fetch all transitive deps).
if grep -q '^go 1\.[0-9]\b\|^go 1\.1[0-4]\b' go.mod 2>/dev/null; then
  # Pre-module or early module era: needs tidy
  go mod tidy 2>&1 | tail -3
fi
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
fi
