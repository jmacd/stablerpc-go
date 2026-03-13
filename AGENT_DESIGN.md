# Agent-Driven Instruction Language for stablerpc-go Production

*Design document — March 2026*

---

## Problem

`stablerpc-step.sh` is 862 lines of bash/sed/Python regex encoding what are
fundamentally **AST-level Go transformations**: renaming structs, converting
types to interfaces, changing field types, sealing interfaces, wrapping
function literals, relocating symbols between packages. It's fragile (regexes
can't parse Go), untestable, and the complexity will compound as v0.x module
relocations and downstream OTel repo adaptation are added.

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

## Open Questions

1. **Instruction format**: YAML (structured, toolable) vs Markdown with
   YAML frontmatter (more readable, better for agent consumption) vs
   a custom DSL?

2. **Condition evaluation**: Some transforms have preconditions (e.g.,
   "only if ClientStream embeds Stream"). Encode as toolkit query
   calls in the YAML, or let the agent evaluate natural language conditions?

3. **Granularity**: One instruction file per transition (172 files, most
   nearly empty) vs one file per "era" (group adjacent patch releases)?

4. **Toolkit boundary**: How much intelligence in the toolkit vs the
   runner/agent? E.g., `struct-to-sealed-interface` could be one big
   toolkit function or 10 small ones composed by the runner.

5. **Error recovery**: When a transform fails (unexpected AST structure),
   should the runner stop, skip, or call the agent for help?
