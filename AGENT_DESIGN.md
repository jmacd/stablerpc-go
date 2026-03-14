# Agent-Driven Instruction Language for stablerpc-go Production

*Design document — March 2026*

---

## Problem

`stablerpc-step.sh` was 862 lines of bash/sed/Python regex encoding what are
fundamentally **AST-level Go transformations**: renaming structs, converting
types to interfaces, changing field types, sealing interfaces, wrapping
function literals, relocating symbols between packages. This was replaced
in iteration 3 with a proper Go AST toolkit (`cmd/stablerpc-toolkit/`) and
a YAML instruction file, reducing the script to 206 lines.

But encoding all this as a rigid Go tool with 12 transform types and a
hard-coded version matrix has its own problem: the transformations are
**context-dependent, version-variant, and still evolving**. A tool that
encodes Fix A–L as Go code just moves the complexity — it doesn't reduce it.

## Key Insight

The real workflow is:

1. A **human** (with hindsight) knows what needs to happen at each version
2. A **machine** (Go AST tools) can reliably execute syntactic rewrites
3. **Previous iteration results** (gorelease output, build errors) tell you
   whether it worked
4. The same transformations must also be applied to **downstream consumers**
   (OTel Go repos) to validate the stablerpc-go API surface

This is an **agent loop**, not a compiler pass.

## Proposed Architecture: Instruction Files + AST Toolkit + Agent Loop

### Three Layers

```
┌─────────────────────────────────────────────────┐
│  Layer 1: Instruction Files (per-version)       │
│  Human-readable, machine-parseable YAML/Markdown│
│  One file per grpc-go release transition        │
│  Collaboratively authored (human + AI)          │
└────────────────┬────────────────────────────────┘
                 │ reads
┌────────────────▼────────────────────────────────┐
│  Layer 2: AST Toolkit (Go library)              │
│  Reusable primitives for Go source rewriting    │
│  go/ast + go/parser + go/printer + astutil      │
│  Each primitive is a well-tested function       │
└────────────────┬────────────────────────────────┘
                 │ called by
┌────────────────▼────────────────────────────────┐
│  Layer 3: Agent / Runner                        │
│  Interprets instructions, calls toolkit         │
│  Reads gorelease/build output as feedback       │
│  Can be automated or interactive                │
└─────────────────────────────────────────────────┘
```

---

## Layer 1: Instruction Files

Each grpc-go version transition gets an instruction file. These are the
**knowledge** — what needs to happen, expressed in a hybrid format that
is both human-readable and machine-parseable.

### Example: stablerpc-go transition

```yaml
# instructions/v1.0.5-to-v1.2.0.yaml
transition:
  from: v1.0.5
  to: v1.2.0

context: |
  ServiceConfig struct is introduced in rpc_util.go with fields
  Methods (map[string]MethodConfig) and an LB field (Balancer type).
  This struct will later move to service_config.go (v1.8.0) then
  mutate substantially. With hindsight, we convert it to a sealed
  interface from day one.

steps:
  - action: seal-interface
    description: >
      Add unexported method privateStream() to the Stream interface
      in stream.go. Also add privateStream() method to every struct
      that implements RecvMsg in the same file.
    target:
      file: stream.go
      interface: Stream
    seal_method: privateStream
    condition: >
      Only if ClientStream still embeds Stream (check AST for
      embedded identifier "Stream" in ClientStream interface)

  - action: struct-to-sealed-interface
    description: >
      Convert ServiceConfig struct to a sealed interface. The struct
      becomes unexported serviceConfigImpl. Exported fields become
      interface methods. All pointer-to-struct usages (*ServiceConfig)
      become interface values (ServiceConfig).
    target:
      file: rpc_util.go
      struct: ServiceConfig
    impl_name: serviceConfigImpl
    interface_file: serviceconfig_compat.go
    patch_source: patches/v1.2.0/serviceconfig_compat.go
    field_rewrites:
      Methods: { method: "Methods()", access: ".methods" }
      LB: { unexport: "lbBalancer", note: "Balancer type at this version" }
    affected_files:
      - clientconn.go
      - service_config.go

  - action: const-to-func
    description: >
      Convert `const Version = "X.Y.Z"` to `func Version() string`.
      Also fix grpcUA which uses Version in a const expression:
      change `const grpcUA = "grpc-go/" + Version` to
      `var grpcUA = "grpc-go/" + Version()`.
    target:
      files: [rpc_util.go, version.go]
      symbol: Version
    dependent_fixups:
      - pattern: '"grpc-go/" + Version'
        replace: '"grpc-go/" + Version()'
      - pattern: 'const grpcUA ='
        replace: 'var grpcUA ='

  - action: functype-to-interface
    description: >
      Convert `type DialOption func(*dialOptions)` to an interface
      with apply method, plus EmptyDialOption and funcDialOption adapter.
    target:
      files: [clientconn.go, dialoptions.go]
      type: DialOption
    param_type: "*dialOptions"
    method: apply
    adapter: funcDialOption
    constructor: newFuncDialOption
    empty: EmptyDialOption
    call_site_rewrites:
      - pattern: 'opt(&cc.dopts)'
        replace: 'opt.apply(&cc.dopts)'
    also_wrap_literals_in: "*.go"

  - action: inject-file
    description: >
      Copy serviceconfig_compat.go from patches. This file defines
      the ServiceConfig interface, its methods, and NewServiceConfig.
    source: patches/v1.2.0/serviceconfig_compat.go

previous_iteration_notes: |
  This transition was CLEAN in iteration 2 (gorelease showed only
  compatible additions: MethodConfig, ServiceConfig, Peer, etc.)
  No root-package incompatible changes.
```

### Key properties of instruction files

- **Hybrid format**: Structured YAML fields for the toolkit to parse +
  natural language `description` fields for human/agent understanding
- **Self-documenting**: Each step explains _why_, not just _what_
- **Version-aware context**: The `context` field explains what's happening
  in grpc-go at this transition, providing hindsight reasoning
- **Previous iteration feedback**: The `previous_iteration_notes` field
  captures what gorelease reported last time, so the agent can focus
  on remaining issues
- **Downstream applicability**: The same instruction format works for
  "adapt OTel repo X to use stablerpc-go version Y"

### Example: downstream OTel adaptation

```yaml
# instructions/downstream/otel-collector-v1.30.0.yaml
target_repo: opentelemetry-collector
stablerpc_version: v1.30.0
grpc_version_equivalent: v1.30.0

steps:
  - action: rewrite-imports
    description: >
      Replace google.golang.org/grpc with stablerpc.io/grpc
      in all .go files.
    from: google.golang.org/grpc
    to: stablerpc.io/grpc

  - action: adapt-removed-symbol
    description: >
      The collector uses grpc.WithBalancer in xds tests.
      This symbol moved to xbalancer. Update import and
      qualifier.
    symbol: WithBalancer
    old_package: grpc
    new_package: stablerpc.io/grpc/balancer/xbalancer
    files_affected:
      - xds/internal/test/e2e/*.go

  - action: adapt-type-change
    description: >
      grpc.ServiceConfig changed from struct to interface.
      Replace struct literal construction with NewServiceConfig().
    before: 'grpc.ServiceConfig{Methods: m}'
    after: 'grpc.NewServiceConfig(m)'
```

---

## Layer 2: AST Toolkit

A Go library of rewriting primitives. Each is a small, testable function.
Built on `go/ast` + `go/parser` + `go/printer` + `golang.org/x/tools/go/ast/astutil`.

### Why these tools and not `go/analysis`

The `go/analysis` framework is designed for analyzers that report diagnostics
on loadable, type-checkable packages. Our situation is different:

- Source code may not compile until _after_ all transforms are applied
- We don't need type information — transforms are syntactic
- We need to _rewrite_ files, not report diagnostics
- The `SuggestedFix` mechanism targets editors, not bulk rewrites

`go/ast` + `go/parser` + `go/printer` is what `gofmt`, `gorename`, and
`gofumpt` use. It can parse individual `.go` files without resolving
dependencies, modify ASTs in-memory, and write back preserving comments.

### Toolkit structure

```
toolkit/
  parse.go          Parse/write Go files (tolerant of broken deps)
  seal.go           SealInterface(file, ifaceName, methodName)
  rename.go         RenameDecl(file, old, new), UnexportSymbol(...)
  convert.go        ConstToFunc, ConstToVar, FuncTypeToInterface
  struct.go         RenameStruct, AddField, ChangeFieldType
  inject.go         CopyFile with import rewriting
  rewrite.go        RewriteImports, RewriteCallSites
  query.go          FindInterface, FindStruct, HasEmbedded, FindFieldAccess
```

These are **not version-aware**. They don't know about grpc-go or
stablerpc-go. They're generic Go AST operations. The version knowledge
lives entirely in the instruction files.

### Query primitives

The `query.go` primitives are crucial — they let the agent (or a
deterministic runner) _inspect_ the source before deciding what to do:

```go
// Does interface X embed interface Y?
HasEmbedded(file, "ClientStream", "Stream") → true/false

// What fields does struct X have?
StructFields(file, "ServiceConfig") → [{Name:"Methods", Type:"map[string]MethodConfig"}, ...]

// Find all call sites of function/method X
FindCallSites(dir, "RegisterChannel") → [{File:"clientconn.go", Line:42}, ...]
```

---

## Layer 3: Agent / Runner

Two modes of operation, sharing the same instruction files and toolkit.

### Mode A: Deterministic Runner (automated replay)

```
stablerpc-run --instructions instructions/v1.0.5-to-v1.2.0.yaml \
              --dir ./output
```

Parses the YAML, calls toolkit functions in order, reports success/failure.
This replaces the Fix A–L section of stablerpc-step.sh.

The runner is simple — it's a YAML-to-function-call mapper. Complexity
lives in instructions (knowledge) and toolkit (mechanics), not the runner.

### Mode B: AI-Assisted Agent (new version onboarding / iteration)

When bringing in a new grpc-go release or fixing a failed transition:

1. Agent reads the instruction file (or a template)
2. Agent reads previous gorelease output for this transition
3. Agent uses the AST toolkit query functions to inspect current source
4. Agent applies transformations, consulting the instruction descriptions
5. Agent runs `go build`, reads errors, adjusts
6. Agent runs `gorelease`, reads output, iterates
7. Agent updates the instruction file with what it learned

This is the **collaborative authoring loop**: human writes initial
instructions based on hindsight knowledge, agent refines them based on
actual build/gorelease results, human reviews and commits.

---

## How This Replaces the Current System

### Before (stablerpc-step.sh)

```
grpc-go tag → sed/Python regex soup → hope it compiles → gorelease
```

### After

```
grpc-go tag → instruction file → toolkit primitives → verify → gorelease
     ↑                                                    │
     └──── agent reads gorelease output, updates file ────┘
```

### Mapping current Fixes to instruction actions

| Fix | Current (shell) | New (instruction action) |
|-----|----------------|--------------------------|
| A | 25 lines sed/Python | `seal-interface` |
| B | 20 lines Python | `add-method` |
| C | 5 lines sed | `retain-const` |
| D | 15 lines sed | `const-to-func` |
| E | **200+ lines Python** | `struct-to-sealed-interface` |
| F | **100+ lines Python** | `functype-to-interface` |
| G | 60 lines Python | `functype-to-interface` (reuse) |
| H | 30 lines sed/Python | `change-field-type` |
| H2 | 8 lines sed | `add-field` |
| I | 70 lines sed/Python | `unexport-symbol` |
| K | 2 lines (patch copy) | `inject-file` |
| L | 20 lines Python | `const-to-var` |

### What stays in shell

- Proxy setup (step 1) — pure shell, fine as-is
- Git archive extraction (step 2) — fine
- Git commit/tag (step 5) — fine
- Gorelease invocation (step 6) — fine

Step 3 becomes: `stablerpc-run --instructions ... --dir ...`

---

## Implementation Roadmap

1. **Design the instruction schema** — YAML structure, action types,
   condition syntax
2. **Build AST toolkit** — parse.go, query.go, then one file per
   rewrite primitive
3. **Build deterministic runner** — YAML parser → toolkit caller
4. **Write instruction files** — Start with v1.0.5→v1.2.0 through
   v1.14.0→v1.15.0 (the range where most fixes activate)
5. **Integration test** — run replay with new system, compare gorelease
   output to known-good results
6. **Write downstream instruction templates** — for OTel repos
7. **Agent integration** — the AI-assisted mode for new version onboarding

---

## Two Phases

### Phase 1: Convergence (with hindsight)

Replay all grpc-go releases (v1.0.5 → latest) with full hindsight,
applying the instruction files and toolkit until the process reaches a
**fixed point** — running it again produces semantically equivalent
output. Non-determinism is acceptable; the goal is structural
equivalence, not bit-identical output.

Once converged, commit the artifacts. The replay process becomes a
**reproducibility test**, not a production pipeline. We should arrive
at the same changes — maybe not exactly, but semantically or
structurally equivalent modulo the multi-module stablerpc-go layout
vs. the single grpc-go v1.x module.

This phase does not need MCP. It's an iterative agent-assisted process
that terminates.

### Phase 2: Forward-only (no hindsight)

After convergence, stablerpc-go is announced and enters forward-only
mode. Each new grpc-go release is onboarded using only the playbook's
forward-compatible techniques:

- Add new function/method alongside old
- Deprecate-and-retain
- Sealed interface extension
- Type alias forwarding

No removals. No type identity changes. No hindsight-based relocations.
This is where an MCP server earns its keep — an agent receives the
grpc-go diff, consults the playbook, applies the toolkit, verifies
with gorelease.

The Phase 2 toolkit is simpler than Phase 1. The heavy transforms
(struct-to-sealed-interface, functype-to-interface) are hindsight moves
that only exist in Phase 1.

---

## Ecosystem Generality

The tool is not specific to OTel. Different downstream ecosystems will
run the same process against their own dependency sets and may arrive at
**different outcomes** — and that's a feature.

The OTel repositories (opentelemetry-go, opentelemetry-go-contrib,
opentelemetry-collector, opentelemetry-collector-contrib) use a
particular subset of the grpc-go API. The v0.x module boundaries and
symbol relocations are shaped by which symbols OTel actually imports.

A project like Kubernetes uses a broader (and different) slice of the
grpc-go API surface. Running the same convergence process against the
k8s dependency graph would produce a different — but equally valid —
stablerpc-go module layout, with different symbols landing in v0.x vs
staying in v1.x.

**We will publish the tool and let each ecosystem run it themselves.**

This means:

- The instruction files for Phase 1 are ecosystem-specific. OTel's
  instruction set is one instance; k8s would produce another.
- The AST toolkit and the playbook techniques are universal.
- The per-ecosystem output is a **validated module layout** for that
  ecosystem's actual usage of grpc-go.
- Each ecosystem converges independently, commits its own artifacts,
  and enters its own Phase 2.

The published tool includes the toolkit, the runner, the playbook, and
documentation for how to run Phase 1 convergence against an arbitrary
set of downstream repositories. The instruction files are the
ecosystem-specific artifact that comes out of convergence.

### The `go vet` Model: Ecosystem-Wide Migration

The AST toolkit is designed to follow the `go vet` model — a tool that
every Go project can run against its own codebase to migrate from
grpc-go to stablerpc-go automatically.

When stablerpc-go is announced, the migration story for any Go project
is:

```
go install stablerpc.io/cmd/stablerpc-migrate@latest
stablerpc-migrate ./...
```

This tool inspects the project's source, identifies grpc-go API usage,
and rewrites it to use the stablerpc-go equivalents:

- Rewrite import paths (`google.golang.org/grpc` → `stablerpc.io/grpc`)
- Relocate symbols that moved to v0.x modules (add appropriate imports)
- Replace struct literal construction with constructor calls where
  types became interfaces
- Update function calls where signatures gained wrapper variants
- Flag usages that need manual review (rare edge cases)

The `go vet` / `go fix` precedent is exact: when Go 1 shipped, `go fix`
automatically rewrote pre-Go 1 code. When `context` moved from
`golang.org/x/net/context` to `context`, tools rewrote imports. The
same model applies here — stablerpc-go provides a mechanical migration
tool that handles the rewrite for every project in the Go ecosystem.

This is the same AST toolkit used in Phase 1 convergence, just packaged
for external consumption. The toolkit primitives (rewrite imports, adapt
removed symbols, adapt type changes) are the building blocks for both
the internal convergence process and the public migration tool.

The key difference from Phase 1: the migration tool doesn't need
hindsight. It operates on a single version of stablerpc-go (the
converged, published one) and rewrites the user's code to match that
API surface. It's a one-shot `go fix`-style transform, not an iterative
replay.

### Version-Targeted Migration

A user currently depending on `google.golang.org/grpc` at v1.x.y can
migrate to any stablerpc-go version they choose:

```
# Migrate to the stablerpc-go release matching your current grpc-go version
stablerpc-migrate --target v1.x.y ./...

# Or migrate directly to the latest stablerpc-go
stablerpc-migrate --target v1.X.Y ./...

# Or any version in between
stablerpc-migrate --target v1.a.b ./...
```

This is critical because users have their own **diamond dependency
problems**. A project pinned to grpc-go v1.45.0 (because that's what
works with their other dependencies) must be able to migrate to
stablerpc-go v1.45.0 — not be forced to jump to the latest. Once
migrated, stablerpc-go's stability guarantee means they can upgrade
to any later v1.X.Y without breakage. But the entry point must match
where they are today.

The migration tool is version-aware:

- At **v1.x.y** (the user's current grpc-go version), the API surface
  of stablerpc-go is a compatible superset of grpc-go at that same
  tag. The migration is mostly import path rewriting plus any symbols
  that were proactively relocated to v0.x modules.

- At **v1.X.Y** (latest), additional symbols may have been deprecated
  or relocated. The tool handles the cumulative rewrites — but since
  stablerpc-go never breaks, the user's code still compiles at any
  version ≥ the one they migrated to.

- At **any version in between**, the same guarantee holds. The user
  picks the stablerpc-go version that fits their dependency graph,
  migrates once, and upgrades freely from that point forward.

This is the core value proposition: **migration is not a cliff**.
Unlike switching to Connect (which is a rewrite) or waiting for
grpc-go v2 (which may never come), migrating to stablerpc-go is a
mechanical, version-matched, non-breaking operation. Every subsequent
upgrade is guaranteed safe by the v1.x stability contract.

### Validation: Full-History Migration Test

The migration tool is validated by applying it across the **entire
release history** of real downstream projects. Specifically:

For each grpc-go version v1.x.y that has a corresponding stablerpc-go
release:

1. Check out each of the five OTel Go repositories at the commit
   where they depended on grpc-go v1.x.y
2. Run `stablerpc-migrate --target v1.x.y` against that checkout
3. Verify the result compiles and tests pass against stablerpc-go
   v1.x.y

The five OTel repositories are:

- `opentelemetry-go`
- `opentelemetry-go-contrib`
- `opentelemetry-collector`
- `opentelemetry-collector-contrib`
- `opentelemetry-go` (instrumentation)

This produces a **complete proof** that the migration tool works at
every version boundary — not just the latest, but across the entire
history of a major downstream ecosystem. If `stablerpc-migrate` can
mechanically update every historical version of OpenTelemetry using
only the tool and the input instructions, then it can handle any
project in the Go ecosystem.

This is the convergence test for the migration tool itself: the tool
and instruction files are correct when they can replay the full OTel
history without manual intervention. Any failure points back to a
missing instruction or a toolkit bug, which gets fixed and re-tested.

The same validation approach applies to any other ecosystem that
wants to run the process. A Kubernetes validation pass would check
out historical k8s commits, run the migration tool, and verify. The
tool is proven correct by exhaustive historical replay against real
code, not by unit tests against synthetic examples.

---

## The GOPROXY Bridge: Solving Protobuf Type Identity

### Problem

External proto-generated stubs — from `github.com/envoyproxy/go-control-plane`,
`github.com/cncf/xds/go`, and any other module that re-exports gRPC service
stubs — are compiled against `google.golang.org/grpc`. Their function
signatures use `grpc.CallOption`, `grpc.ClientConnInterface`,
`grpc.ServiceRegistrar`, etc. Our module is `github.com/jmacd/stablerpc-go`
with types named `stablerpc.CallOption`, `stablerpc.ClientConnInterface`, etc.
Go's nominal type system treats these as incompatible: you cannot pass a
`stablerpc.CallOption` where `grpc.CallOption` is expected, even if the types
are structurally identical. This causes 96 of 172 transitions to fail with
subpackage build errors.

### Why `replace` Doesn't Work

The obvious solution is a `replace` directive:

```
replace google.golang.org/grpc => ./compat/grpcbridge
```

This works for `go build`. But `gorelease` — our verification tool —
**deliberately strips replace directives** when loading packages:

> "We load packages from a temporary external module so that replace and
> exclude directives are not applied"
> — [gorelease source](https://pkg.go.dev/golang.org/x/exp/cmd/gorelease)

The `vendor/` directory is likewise excluded by the Go module zip spec.
Neither local workaround survives gorelease's isolation model.

### Solution: Type-Alias Bridge via File GOPROXY

Go's module proxy protocol (`go help goproxy`) supports `file:///` URLs:

> "even a site serving from a fixed file system (including a file:/// URL)
> can be a module proxy."

We exploit this by placing a **type-alias bridge module** in the local file
proxy under the module path `google.golang.org/grpc`. When gorelease resolves
transitive dependencies, the file proxy intercepts the request and returns our
bridge instead of the real grpc-go.

#### The Bridge Module

The bridge declares `module google.golang.org/grpc` and `package grpc`, but
its Go source contains only type aliases and forwarding functions:

```go
package grpc

import stablerpc "github.com/jmacd/stablerpc-go"

type CallOption = stablerpc.CallOption           // alias: same type
type ClientConnInterface = stablerpc.ClientConnInterface
type ServiceRegistrar = stablerpc.ServiceRegistrar
type Server = stablerpc.Server
// ... plus ClientStream, ServerStream, UnaryServerInterceptor, etc.
```

Go type aliases (`type X = Y`) make the two names refer to the **same
underlying type**. When an envoy proto stub declares a function parameter
of type `grpc.CallOption`, the compiler resolves it to `stablerpc.CallOption`
— they are identical. `*stablerpc.Server` satisfies `grpc.ServiceRegistrar`.

The bridge also includes subpackages `codes/` and `status/` for the small
number of proto stubs that import those.

#### The Proxy Layout

For each transition, we build the bridge and install it at:

```
/tmp/gorelease-proxy/google.golang.org/grpc/@v/
  v1.64.0.info    # {"Version":"v1.64.0","Time":"2020-01-01T00:00:00Z"}
  v1.64.0.mod     # module google.golang.org/grpc; require stablerpc-go PREV_TAG
  v1.64.0.zip     # module zip containing the bridge source
  list            # one version per line
```

The version (e.g., `v1.64.0`) matches whatever version the root go.mod
resolves `google.golang.org/grpc` to. This is discovered dynamically:

```bash
GRPC_VER=$(go list -m -f '{{.Version}}' google.golang.org/grpc)
```

The `list` file is built by scanning all `.info` files in the directory,
so bridge versions accumulate across transitions (each grpc-go version may
resolve a different google.golang.org/grpc version).

#### Version Resolution: Why PREV_TAG

The bridge's `go.mod` requires `github.com/jmacd/stablerpc-go` at
**PREV_TAG** (the base version), not NEXT_TAG (the release being tested).
This is because gorelease loads the base version first from the proxy, which
triggers bridge resolution. The bridge must find our module in the proxy —
and only PREV_TAG has already been published there by the previous step.

The release version uses gorelease's local `modRoot` directly, so it doesn't
need proxy resolution.

#### Activation and Cache Clearing

The bridge activates only when `type ServiceRegistrar` exists in `server.go`
(v1.32.0+). Before that, not all boundary types exist and external proto
stubs don't appear in subpackages.

Before each gorelease run, we clear the Go module cache entries for both
`google.golang.org/grpc` and our own module to prevent stale resolution:

```bash
rm -rf "$GOPATH/pkg/mod/cache/download/google.golang.org/grpc"
rm -rf "$GOPATH/pkg/mod/google.golang.org/grpc@$GRPC_VER"
```

gorelease is then invoked with:

```bash
GOPROXY="file:///tmp/gorelease-proxy,direct" gorelease -base=PREV -version=NEXT
```

The `file:///` proxy is checked first. If the module is found there, it's
used. The `,direct` fallback allows all other modules (protobuf, envoy,
cncf, etc.) to resolve normally from the network.

#### Why This Works Where Nothing Else Does

1. **replace directives** — stripped by gorelease. ❌
2. **vendor/** — excluded by module zip spec. ❌
3. **File GOPROXY** — gorelease uses GOPROXY like any Go tool. ✅

The key insight is that gorelease's isolation is implemented by building
a temporary external module, but it still honors the `GOPROXY` environment
variable. The file proxy is not a hack or undocumented behavior — it is
the canonical way to serve modules in air-gapped or controlled environments.

#### Boundary Type Inventory

The complete set of types that cross the stablerpc/grpc boundary (all
derived from envoy and cncf proto stubs):

| Type | Used By |
|------|---------|
| `CallOption` | All `*_grpc.pb.go` client methods |
| `ClientConnInterface` | Generated client constructors |
| `ClientStream` | Streaming client interfaces |
| `ServerStream` | Streaming server interfaces |
| `ServiceRegistrar` | Generated `Register*Server()` functions |
| `ServiceDesc` | Generated `*_ServiceDesc` vars |
| `MethodDesc` | Service descriptor method lists |
| `StreamDesc` | Service descriptor stream lists |
| `UnaryServerInterceptor` | Server option patterns |
| `UnaryServerInfo` | Interceptor parameters |
| `UnaryHandler` | Interceptor parameters |
| `Server` | `NewServer()` forwarding |
| `SupportPackageIsVersion{3-9}` | Proto stub version gate constants |
| `codes.Code` | Status code parameters |
| `status.Errorf` | Error construction |

**None of these types are modified by our stability fixes.** They are
stable across all grpc-go versions from their introduction onward. This
is what makes the alias bridge safe — we are aliasing identical types.

---

## Open Questions (Resolved)

1. **Instruction format**: YAML. One master file
   (`instructions/stability-fixes.yaml`) with conditions, not per-transition.
   ✅ Resolved in iteration 3.

2. **Condition evaluation**: Toolkit query calls in YAML. Supported conditions:
   `file_exists`, `file_contains`, `not_file_contains`, `embeds-in-file`.
   ✅ Resolved in iteration 3.

3. **Granularity**: One master instruction file with conditions (not 172 files).
   Each step self-gates. ✅ Resolved in iteration 3.

4. **Toolkit boundary**: Large transforms (`struct-to-sealed-interface`,
   `functype-to-interface`) are single toolkit functions composed of smaller
   helpers. The runner handles sequencing and cross-file text-based rewrites.
   ✅ Resolved in iteration 3.

5. **Error recovery**: `skip_if_missing` flag for graceful degradation.
   Conditions gate steps; missing files/symbols are skipped rather than errored.
   ✅ Resolved in iteration 3.
