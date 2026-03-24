# Agent-Driven Instruction Language for stablerpc-go Production

*Design document — March 2026*

---

## Vision

stablerpc-go is a stability-guaranteed fork of grpc-go. Every grpc-go
release from v1.0.5 through v1.79.1 (172 transitions, 173 tags) is
replayed through an automated pipeline that applies stability fixes,
builds, and verifies with `gorelease` that **zero public API
incompatibilities exist — in any package, at any version, with no
exceptions**.

stablerpc-go presents the **stable API that grpc-go should have been**.
It is not a drop-in replacement that compiles grpc-go code unchanged —
it is a redesigned API surface that users migrate to **once**, and then
never break again. The migration from grpc-go to stablerpc-go may
require code changes. After migration, zero breaks forever.

The standard for post-migration stability is absolute: a user on
stablerpc-go v1.X.Y upgrades to any later v1.X+N.Y and **nothing
breaks**. Not "almost nothing." Not "nothing important." Nothing.

This means the API must be designed with hindsight:
- If an interface was **eventually sealed** by upstream, it is sealed
  from its introduction in stablerpc-go.
- If a struct field's **type changed**, the field uses an interface
  type (or purpose-built wrapper) from introduction.
- If a function **signature changed**, the stable signature is used
  from introduction. The old signature may never exist.
- If a type was **moved**, it is defined in its final location from
  the start, with aliases at the original location.
- Anything that crosses the **library/user boundary** and may evolve
  is an interface from introduction.

The migration experience should be:
- Clear: the API surface is clean and intentional.
- Toolable: prefer designs where callsites can be fixed with `go fix`.
- Deprecation-friendly: prefer functions over embedding, so old APIs
  can be marked `// Deprecated:` and migrated via standard Go tools.

The module path is `go.stablerpc.io/grpc` with `package grpc` retained.

### Design Principles

1. **Nothing is ever removed.** APIs are deprecated, never deleted.
   gorelease treats any removal as incompatible. Deprecated APIs remain
   forever, compiling and working. `go fix` migrates users to replacements.

2. **Functions over embedding for evolution.** When evolving an API,
   prefer functional options and constructor parameters over embedded
   struct fields. A function like `WithExitIdle(func())` can be
   deprecated — marked `// Deprecated:`, migrated with `go fix`, and
   understood clearly by users. An embedded struct field like
   `BaseBalancer` cannot be deprecated and is permanent. Functions are
   the better evolution primitive.

3. **Sealed interfaces with constructors.** Interfaces that the package
   provides (not user-implemented) should be sealed with an unexported
   method and constructed via `NewX(opts ...Option)`. New capabilities
   are added as new options — never as direct method additions, even
   though gorelease permits it on sealed interfaces. This maximizes
   visibility and deprecation flexibility. See the [OTel Collector
   Component Interface Guidelines](https://github.com/open-telemetry/opentelemetry-collector/pull/14532)
   for the canonical pattern.

4. **The moral high ground.** Every technique used must be one that
   reasonable engineers with perfect hindsight would agree is the right
   design.

5. **Interfaces at the API boundary.** Any type that crosses the
   boundary between library and user should be an interface, not a
   concrete type — unless the concrete type is provably stable (string,
   int, error, standard library types). Concrete library-defined types
   in public struct fields or function signatures lock the API to that
   exact type forever. An interface absorbs evolution: the concrete
   implementation can change without changing the API surface. This
   follows the OTel Collector rule: public interfaces must refer to
   other public interfaces, not concrete types.

6. **Experimental API graduation.** Packages that were genuinely
   experimental (marked "EXPERIMENTAL", undergoing breaking changes)
   are classified as v0.x until they stabilize. Pre-graduation breaks
   are documented churn, not stability failures. Each package has a
   specific graduation version recorded in `check-v1x-results.sh`.

7. **Versioned constructors for hot-path interfaces.** When an
   interface is on a performance-critical path (per-message stats,
   per-request processing), do NOT wrap every data type in an adapter
   interface — the per-event overhead is real. Instead, keep data
   types concrete and put the evolution seam in the **constructor**:
   a versioned factory function returning `(Interface, error)`.

   The constructor is the cold path (runs once at startup). The hot
   path (per-event dispatch) uses concrete types with zero overhead.
   Evolution happens by introducing new constructor versions
   (`NewHandlerV2`, `NewHandlerV3`). Old constructors are deprecated
   and eventually return an error — builds never break, but users who
   don't migrate lose functionality at runtime. This gives the
   upstream team a controlled, multi-release deprecation cycle.

   See Playbook §7.16 (Versioned Constructor with Runtime Deprecation)
   for the complete pattern with code examples.

### Deliverables

1. **The Playbook** (PLAYBOOK.md): The most valuable output of this
   project. A verified-complete catalog of techniques for absorbing
   every category of Go API break into a stable v1.x module. Verified
   by empirical replay against grpc-go's full v1.x history. Includes
   the Breaking Change Registry (§11): every root-package break from
   v1.0.5 through v1.79.1 mapped to the technique that fixes it.
   Reusable by any Go ecosystem project facing similar stability
   challenges.

2. **stablerpc-go**: The complete release history, gorelease-verified.

3. **stablerpc-migrate** = `go fix`: Migration from grpc-go to
   stablerpc-go for any user project, powered by Go 1.26's `go fix`
   command and the `//go:fix inline` directive. No custom tool needed —
   `go fix ./...` rewrites the user's code automatically. See
   "Two-Tool Architecture" below.

4. **The toolkit and process**: Reusable by any ecosystem (OTel, k8s,
   etc.) to run their own convergence process.

---

## The Iterative Convergence Process

The core workflow is an agent-driven loop:

```
  ┌──────────────────────────────────────────────────────┐
  │  1. Replay: bash cmd/run-replay.sh [start] [end]    │
  │  2. Monitor: tail -f /tmp/replay-latest.log         │
  │  3. Check: bash cmd/check-results.sh                │
  │  4. Detail: bash cmd/detail-results.sh              │
  │  5. Analyze breaks, design fixes                    │
  │  6. Implement (patches, YAML, toolkit)              │
  │  7. Go to 1                                         │
  └──────────────────────────────────────────────────────┘
```

**The agent's role**: Drive this process toward continuous improvement.
The agent:
- Runs replays and interprets results
- Categorizes breaks (removal, type change, package move)
- Designs fixes using PLAYBOOK.md techniques
- Implements fixes as patches, YAML instructions, or toolkit code
- Validates that fixes work without introducing regressions
- Updates documentation (ITERATIONS.md, AGENT_DESIGN.md)
- Commits each iteration as a checkpoint

**The human's role**: Supervise and direct. Review design decisions,
resolve ambiguities, set priorities, and ensure the work meets
first-class quality standards. The human may interact with the agent
at any time during long-running operations.

### Running Replays as Background Tasks

Full replays take hours. **Always launch replays as detached background
processes** so the human can interact with the agent while work proceeds.

Use the `run-replay.sh` wrapper — it handles cleanup, logging, and
backgrounding:

```bash
# Full replay (background, logged)
bash cmd/run-replay.sh

# Spot replay for a specific range
bash cmd/run-replay.sh v1.0.5 v1.34.0

# Monitor progress
tail -f /tmp/replay-latest.log

# Check partial results as they arrive
bash cmd/check-results.sh results/gorelease/latest
```

**Do NOT** compose ad-hoc command lines for replays. Do NOT run replays
in the foreground. Do NOT pipe replay output to `| tail` or other
filters that discard the full log. The wrapper script exists so that
every replay is launched the same way, with the same logging, every time.

While a replay runs, the agent should:
- Discuss in-progress results, strategy, and next steps with the human
- Monitor progress: `tail -20 /tmp/replay-latest.log`
- Check partial results: `ls results/gorelease/latest/ | wc -l`
- Analyze failures as they appear — don't wait for completion
- Work on patches, documentation, or toolkit improvements in parallel

**Never block the session waiting for a replay to finish.** The human
expects to be able to talk to the agent throughout the process — reviewing
results, asking questions, and making decisions while the replay runs.

**Convergence**: The process terminates when a full replay produces **zero
incompatible changes in every package (root and subpackages) across all
172 transitions**. Not "zero root-package breaks." Not "close to zero."
Zero, everywhere, always. Each iteration should strictly improve on the
previous — fewer breaks, better analysis, more robust tooling. The
iteration log (ITERATIONS.md) tracks progress.

### Iteration Efficiency (Lessons from Iterations 1–9)

Full replays (172 transitions) take many hours. The agent must
minimize wasted replay cycles:

1. **Spot-test before full replay.** When a fix targets a specific
   version range, run `stablerpc-step.sh` on just those 2–3
   transitions first. A 3-transition spot-check takes minutes. Use
   full replays for confirmation, not debugging.

2. **Understand build ≠ gorelease.** A change that passes `go build`
   may fail `gorelease`. gorelease loads the *base* version from the
   GOPROXY zip in an isolated context. Subpackages, replace directives,
   and local files that exist in the working tree may not resolve
   from the proxy. After any change that introduces a new import
   dependency (especially on a subpackage that was removed upstream),
   verify with a targeted gorelease run.

3. **Diff against the previous iteration.** After each replay, compare
   result counts against the previous iteration. Any metric that
   *increases* (failures, root incompatibles) is a regression that
   should be diagnosed before proceeding.

4. **Use a smoke test set.** These ~10 transitions cover the hardest
   version boundaries and catch most regressions:
   - v1.0.5→v1.2.0, v1.7.5→v1.8.0, v1.12.2→v1.13.0, v1.19.1→v1.20.0
   - v1.29.1→v1.30.0, v1.33.3→v1.34.0, v1.45.0→v1.46.0
   - v1.57.2→v1.58.0, v1.65.1→v1.66.0, v1.78.0→v1.79.0

5. **Commit between sub-runs.** Before launching a new replay, commit
   the current state (even if incomplete) with a message like
   "iter 9b: fix naming import, channelz still broken." This prevents
   loss of intermediate work and creates a debugging journal.

   **IMPORTANT: Only commit `results/gorelease/` after a replay completes.**
   Mid-replay commits capture partial results and delete files from
   the previous iteration that haven't been regenerated yet. The
   replay-all.sh script writes a `.in-progress` marker to
   `results/gorelease/` that is removed on completion. If this marker
   exists, exclude `results/gorelease/` from commits. Commit patches,
   instructions, and toolkit changes at any time — just not results.

6. **Classify failures by error message, not just count.** Different
   error patterns (e.g., "cannot find module" vs. "invalid version"
   vs. "incompatible changes") indicate different root causes. Triage
   each class separately.

### Quality Standards

- **Zero incompatible changes. No exceptions.** gorelease must report
  zero incompatible changes in every package (root and all subpackages)
  across every transition. "Close to zero" is not acceptable. Every
  break represents a real user whose code would fail to compile. The
  v1.x stability guarantee is absolute.

- **Forwarding over stubbing**: When upstream removes or relocates a
  feature, the retained API must **forward to the replacement**, not
  return zero values or no-op. A `WithBalancerName` that returns
  `EmptyDialOption{}` when the functionality moved to
  `WithDefaultServiceConfig` is a bug — the user's intent is lost.
  Stubs are only acceptable when the feature was genuinely deleted with
  no replacement.

- **Sealed interfaces for evolving structs**: Any struct that loses
  fields across versions must be converted to a sealed interface from
  its introduction. This is not optional. Struct field removal is a
  breaking change; the only way to absorb it in Go's type system is
  to not expose the struct directly. The `struct-to-sealed-interface`
  toolkit action exists for exactly this purpose.

- **Sealed interfaces for evolving interfaces**: Any interface that
  gains methods must be sealed (unexported method) from its introduction.
  For cross-package interfaces with external implementors (like
  `balancer.Balancer`), use the embed pattern. For interfaces that are
  only implemented internally (like `balancer.SubConn`), seal directly.

- **Language-aware analysis over syntactic matching**: Prefer Go AST
  tools (`go/ast`, `go/parser`, `go/types`, `astutil`) over regex, sed,
  or grep for any code transformation or analysis. Regex is fragile;
  AST tools understand Go syntax and produce correct results. The only
  acceptable use of regex is for simple text searches in non-Go files
  or shell scripts.

- **Reproducibility**: Running the replay from a clean state should
  produce the same results every time. Non-determinism is a bug.

- **Validation**: Every replay must be checked with `check-results.sh`,
  `check-v1x-results.sh`, and `detail-results.sh`. Silent failures
  (analysis gaps, build errors swallowed by `|| true`) are unacceptable.

- **Distribution quality**: The toolkit code, scripts, and documentation
  must be clean enough to distribute publicly. This is not internal
  scaffolding — it becomes `stablerpc-migrate`.

---

## Architecture: Instruction Files + AST Toolkit + Agent Loop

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
      Replace google.golang.org/grpc with go.stablerpc.io/grpc
      in all .go files.
    from: google.golang.org/grpc
    to: go.stablerpc.io/grpc

  - action: adapt-removed-symbol
    description: >
      The collector uses grpc.WithBalancer in xds tests.
      This symbol moved to xbalancer. Update import and
      qualifier.
    symbol: WithBalancer
    old_package: grpc
    new_package: go.stablerpc.io/grpc/balancer/xbalancer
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

## Current System Architecture

### Pipeline (`stablerpc-step.sh`)

```
grpc-go tag → patches + AST toolkit → build + verify → gorelease
     ↑                                                    │
     └──── agent reads gorelease output, designs fixes ───┘
```

The pipeline is a 6-step process per transition:

1. **Proxy**: Add previous version to file GOPROXY
2. **Extract**: `git archive` grpc-go at target tag, apply patches, create bridge
3. **Fixes**: Run AST toolkit via YAML instructions (`stability-fixes.yaml`)
4. **Build**: `go mod tidy` + `go build` (with `-mod=mod`)
5. **Commit**: Git commit the transformed source
6. **Verify**: Run gorelease, save results

### Stability Fixes (instruction actions)

| Fix | Action | Description |
|-----|--------|-------------|
| A | `seal-interface` | Seal Stream with unexported method |
| C | `retain-const` | Keep SupportPackageIsVersion3 |
| D | `const-to-func` | Version const → func |
| E | `struct-to-sealed-interface` | ServiceConfig struct → interface |
| F | `functype-to-interface` | DialOption func → interface |
| G | `functype-to-interface` | ServerOption func → interface |
| H | `text-fixups` | MethodConfig pointer fields |
| H2 | `add-field` | BalancerConfig.Dialer |
| L | `const-to-var` | PickFirstBalancerName |
| M | `rewrite-value-to-call` | grpc.Version value→call |
| N | `const-to-var-in-file` | pickFirstName in grpclb |
| O | (deferred→done) | ChannelzMetric: remove-method + adapter pattern, never expose in public API |
| P | `remove-func` | RegisterChannelz (experimental, 3-version lifespan) |
| Q | `remove-func` + patch | WithChannelzParentID: remove upstream, patch provides stable int64 no-op |
| R | `remove-type` + shared pkg | MethodConfig: define in internal/methodconfig, alias from root + internal/serviceconfig |
| — | patch files | Retain removed symbols: Balancer, Address, WithBalancerName, WithServiceConfig, SharedBufferPool, naming/ |

Patch files in `patches/` provide deprecated no-op stubs for all
symbols upstream permanently removed. These are layered by the
version at which the removal occurs (e.g., `patches/v1.30.0/` for
v1.30.0 removals). See PLAYBOOK.md §9.3 and §11 for the complete
registry.

### What stays in shell

- GOPROXY bridge creation and proxy management (step 1, 2)
- Git operations (step 5)
- gorelease invocation and result validation (step 6)

Step 3 is: `stablerpc-toolkit run --instructions ... --dir ...`

---

## Implementation Status

| Milestone | Status |
|-----------|--------|
| Instruction schema (YAML, conditions) | ✅ Done (iter 3) |
| AST toolkit (parse, seal, rename, convert, struct, inject, rewrite) | ✅ Done (iter 3–5) |
| Toolkit: remove-func, remove-method, remove-type, struct-to-alias | ✅ Done (iter 9) |
| Deterministic runner | ✅ Done (iter 3) |
| GOPROXY bridge | ✅ Done (iter 6) |
| Version-aware bridge | ✅ Done (iter 8) |
| Validation scripts | ✅ Done (iter 8) |
| Full replay (0 build errors, 0 analysis failures) | ✅ Done (iter 8) |
| Deprecated stub patches for all removed root symbols | ✅ Done (iter 9) |
| Root-package convergence (0 incompatible) | ✅ Done (iter 11) |
| Sub-package convergence | 🔄 In progress |
| Playbook completeness verification | ✅ Done (iter 9) — all root breaks mapped to techniques |
| Breaking change registry (PLAYBOOK.md §11) | ✅ Done (iter 9) |
| Downstream validation (OTel) | ⬜ Not started |
| `stablerpc-migrate` packaging | ⬜ Not started |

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

### Two-Tool Architecture

There are two distinct source transformation problems, solved by
two different tools:

**Problem 1: Transform grpc-go → stablerpc-go** (internal, runs during
convergence). This modifies the library itself — rewriting imports,
sealing interfaces, relocating types, applying patches. It uses our
bespoke AST toolkit (`cmd/stablerpc-toolkit`) because it's doing things
no general-purpose tool supports: rewriting a library's own declarations,
not its callers. This runs once per version during the replay pipeline.

**Problem 2: Migrate any user project to stablerpc-go** (external,
runs on user code). This is `go fix`. Go 1.26's rewritten `go fix`
command includes a source-level inliner that replaces calls to
deprecated functions with their forwarding bodies, using the
`//go:fix inline` directive (see https://go.dev/blog/gofix and
https://go.dev/blog/inliner).

Every compatibility wrapper we write in stablerpc-go is annotated:

```go
//go:fix inline
func WithBalancerName(name string) DialOption {
    return WithDefaultServiceConfig(
        fmt.Sprintf(`{"loadBalancingPolicy":"%s"}`, name))
}

//go:fix inline
type SharedBufferPool = mem.BufferPool

//go:fix inline
const Invalid = InvalidSecurityLevel
```

When a user runs `go fix ./...`, the Go toolchain replaces their
`grpc.WithBalancerName("round_robin")` with
`grpc.WithDefaultServiceConfig(...)`, handles import management,
parameter substitution, and all the subtle correctness issues
(side effects, shadowing, etc.). Google has used this mechanism
for 18,000+ changelists in their monorepo.

**The key insight**: stablerpc-go's compatibility patches ARE the
migration instructions. Each forwarding function serves two purposes:
1. Makes stablerpc-go compile and maintain API compatibility (Problem 1)
2. Defines the migration path for user code (Problem 2)

The migration story for any Go project is:

```
# Step 1: Switch import paths
go get go.stablerpc.io/grpc@v1.X.Y
# (or use a simple sed/AST tool for import rewriting)

# Step 2: Modernize deprecated API usage
go fix ./...
```

No custom `stablerpc-migrate` binary needed. The Go toolchain does
the heavy lifting. Our job is to write correct forwarding functions
with `//go:fix inline` annotations.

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
`grpc.ServiceRegistrar`, etc. Our module is `go.stablerpc.io/grpc`
with types named `grpc.CallOption`, `grpc.ClientConnInterface`, etc.
Despite sharing the package name `grpc`, Go's nominal type system treats
types from different module paths as incompatible: you cannot pass a
`go.stablerpc.io/grpc.CallOption` where `google.golang.org/grpc.CallOption`
is expected, even if the types are structurally identical.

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

import original "go.stablerpc.io/grpc"

type CallOption = original.CallOption           // alias: same type
type ClientConnInterface = original.ClientConnInterface
type ServiceRegistrar = original.ServiceRegistrar
type Server = original.Server
// ... plus ClientStream, ServerStream, UnaryServerInterceptor, etc.
```

Go type aliases (`type X = Y`) make the two names refer to the **same
underlying type**. When an envoy proto stub declares a function parameter
of type `grpc.CallOption`, the compiler resolves it to
`go.stablerpc.io/grpc.CallOption` — they are identical.

#### Version-Aware Bridge

The bridge is version-aware. Not all boundary types exist at every
grpc-go version:

- **Core types** (CallOption, Server, StreamDesc, etc.): always aliased,
  present from v1.0.5 onward.
- **ClientConnInterface** (v1.27.0+): aliased when present. Before v1.27.0,
  defined as a real interface `{ Invoke(...); NewStream(...) }` satisfied
  by `*ClientConn` (whose methods use aliased parameter types).
- **ServiceRegistrar** (v1.32.0+): aliased when present. Before v1.32.0,
  defined as a real interface `{ RegisterService(*ServiceDesc, interface{}) }`
  satisfied by `*Server`.
- The bridge conditionally imports `"context"` only when real interfaces
  are defined (Go forbids unused imports).

The bridge also includes subpackages `codes/` and `status/` for the small
number of proto stubs that import those.

#### The Proxy Layout

The bridge is served at ALL 177 grpc-go v1.x versions simultaneously
(same content, different version labels):

```
/tmp/stablerpc-replay/proxy/google.golang.org/grpc/@v/
  v1.0.5.info    # {"Version":"v1.0.5","Time":"2020-01-01T00:00:00Z"}
  v1.0.5.mod     # module google.golang.org/grpc; require go.stablerpc.io/grpc PREV_TAG
  v1.0.5.zip     # module zip containing the bridge source
  v1.79.1.info   # same content structure, different version
  v1.79.1.mod
  v1.79.1.zip
  ...            # all 177 versions
  list           # one version per line
```

Serving all versions ensures that any MVS resolution — regardless of
which grpc-go version a transitive dependency requests — finds our
bridge instead of the real grpc-go. This eliminates the need for
per-transition version detection (`go list -m`), which was fragile
at early versions where go-control-plane predated proper go.mod.

#### Version Resolution: Why PREV_TAG

The bridge's `go.mod` requires `go.stablerpc.io/grpc` at **PREV_TAG**
(the base version), not NEXT_TAG (the release being tested). This is
because gorelease loads the base version first from the proxy, which
triggers bridge resolution. The bridge must find our module in the proxy —
and only PREV_TAG has already been published there by the previous step.

The release version uses gorelease's local `modRoot` directly, so it doesn't
need proxy resolution.

#### Activation and Isolation

The bridge activates at ALL grpc-go versions (version-aware, see above).
The `replace` directive in go.mod is only added when external dependencies
need it (envoy/control-plane/cncf deps detected via grep). For early
versions without these deps, the bridge files exist in the proxy but don't
need to be activated locally.

All replay state is isolated under `/tmp/stablerpc-replay/` (GOMODCACHE,
proxy, GOPATH). The module cache is cleaned before each gorelease run to
prevent stale resolution:

```bash
rm -rf "$GOMODCACHE/cache/download/google.golang.org/grpc"
rm -rf "$GOMODCACHE/cache/download/go.stablerpc.io/grpc"
```

gorelease is then invoked with:

```bash
GOPROXY="file://$PROXY_DIR,direct" gorelease -base=PREV -version=NEXT
```

The `file://` proxy is checked first. If the module is found there, it's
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
