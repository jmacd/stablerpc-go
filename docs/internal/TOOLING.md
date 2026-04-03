# Tooling Examination

An inventory and critical examination of the tools built for stablerpc-go:
the Go AST toolkit, the YAML instruction runner, the shell scripts, the
patch system, and the supporting infrastructure.

**Scope**: 4,242 lines of Go (toolkit + runner), 2,243 lines of shell
(14 scripts), 529 lines of YAML (master instruction file), 28 patch
files across 19 version directories, and 37 synthetic go.mod files.

---

## Table of Contents

1. [Architecture Overview](#1-architecture-overview)
2. [The AST Toolkit (Go)](#2-the-ast-toolkit-go)
3. [The Instruction Runner (Go)](#3-the-instruction-runner-go)
4. [The YAML Instruction File](#4-the-yaml-instruction-file)
5. [The Patch System](#5-the-patch-system)
6. [Shell Orchestration](#6-shell-orchestration)
7. [Supporting Infrastructure](#7-supporting-infrastructure)
8. [Regexp and Sed Usage Inventory](#8-regexp-and-sed-usage-inventory)
9. [AST vs Text: Where Each Is Used](#9-ast-vs-text-where-each-is-used)
10. [Strengths](#10-strengths)
11. [Weaknesses and Risks](#11-weaknesses-and-risks)
12. [Recommendations](#12-recommendations)

---

## 1. Architecture Overview

The tooling follows a three-layer architecture:

```
┌─────────────────────────────────────────────────────┐
│  Layer 1: Knowledge (YAML instructions + patches)   │
│  instructions/stability-fixes.yaml  patches/v1.*/   │
├─────────────────────────────────────────────────────┤
│  Layer 2: AST Toolkit (Go library)                  │
│  cmd/stablerpc-toolkit/toolkit/  (10 .go files)     │
├─────────────────────────────────────────────────────┤
│  Layer 3: Orchestration (Shell + Go runner)          │
│  cmd/*.sh (14 scripts)  runner/runner.go            │
└─────────────────────────────────────────────────────┘
```

**Data flow for one version transition:**

```
grpc-go tag
    │
    ▼
stablerpc-step.sh
    ├─ git archive → extract source
    ├─ apply patches (version-aware cumulative copy)
    ├─ rewrite imports (sed: google.golang.org/grpc → go.stablerpc.io/grpc)
    ├─ create GOPROXY bridge (type-alias module)
    ├─ run stablerpc-toolkit (AST fixes via YAML)
    ├─ go mod tidy && go build
    ├─ git commit
    └─ gorelease → results/
```

---

## 2. The AST Toolkit (Go)

**Location**: `cmd/stablerpc-toolkit/toolkit/`
**Size**: 2,139 lines across 9 source files + 814 lines of tests
**Dependencies**: `go/ast`, `go/parser`, `go/token`, `go/printer`, `go/format`,
`golang.org/x/tools/go/ast/astutil`, `regexp`, `golang.org/x/mod/zip`

### File Inventory

| File | Lines | Purpose |
|------|------:|---------|
| `parse.go` | 256 | AST parsing, file I/O, print→reparse→format pipeline |
| `query.go` | 243 | Declaration finding (interfaces, structs, funcs, consts) |
| `transform.go` | 271 | Top-level declaration modifications (seal, rename, remove) |
| `convert.go` | 119 | Const↔var↔func conversions |
| `inject.go` | 61 | File copying with import rewriting |
| `rewrite_calls.go` | 229 | Cross-file value→call transformations |
| `struct_to_iface.go` | 349 | Struct→sealed-interface pattern (hybrid AST+text) |
| `functype_to_iface.go` | 366 | Function type→interface adapter pattern |
| `struct_to_alias.go` | 245 | Struct relocation with type aliases |
| `patches_test.go` | 509 | Patch collision detection tests |
| `toolkit_test.go` | 305 | Unit tests for core transformations |

### Core Types

```go
// GoFile holds a parsed Go file with modification tracking.
type GoFile struct {
    Path  string
    Fset  *token.FileSet
    AST   *ast.File
    Dirty bool
}
```

### Key Capabilities

**Parsing** (`parse.go`):
- `ParseFile(path)` — Parse single file with error tolerance
- `ParseDir(dir)` — Parse all non-test .go files in a directory
- `WriteFile()` — Print→reparse→format pipeline that preserves comment association
- `clearPositions()` — Resets all `token.Pos` values after `astutil.Apply()` mutations

**Querying** (`query.go`):
- `FindInterface`, `FindStruct`, `FindFuncDecl`, `FindMethodDecl`
- `FindConstDecl`, `FindVarDecl`, `FindFuncType`, `FindTypeDecl`
- `HasEmbedded` — check if interface embeds another
- `StructFields`, `InterfaceMethods` — enumerate members

**Transforming** (`transform.go`):
- `SealInterface()` — Add unexported method + implement on structs
- `RemoveFunc()`, `RemoveMethod()`, `RemoveTypeDecl()` — Declaration removal
- `RenameDecl()`, `RenameIdent()`, `UnexportSymbol()` — Renaming
- `RewriteImports()` — Import path replacement
- `AddField()` — Add field to struct

**Converting** (`convert.go`):
- `ConstToFunc()` — `const X = "v"` → `func X() string { return "v" }`
- `ConstToVar()` — `const X = "v"` → `var X = "v"`
- `RetainConst()` — Add backward-compat constant if missing

**Complex Patterns** (`struct_to_iface.go`, `functype_to_iface.go`, `struct_to_alias.go`):
- `StructToSealedInterface()` — Full struct-to-interface conversion with field→method rewrites
- `FuncTypeToInterface()` — `type Opt func(*x)` → interface + adapter + constructor
- `StructToAlias()` — Move struct to internal package, leave type alias

### The Print→Reparse→Format Pipeline

A key design choice. After AST mutations via `astutil.Apply()`, token positions
become inconsistent, which causes `go/printer` to produce mangled output or
misassociate comments. The solution:

```
1. Print modified AST with original FileSet (preserves comment placement)
2. Reparse the printed source (fresh positions, consistent AST)
3. Format with go/format (applies gofmt)
4. Write to disk
```

This is implemented in `WriteFile()` and avoids the `clearPositions()` approach
which was found to break comment association.

---

## 3. The Instruction Runner (Go)

**Location**: `cmd/stablerpc-toolkit/runner/`
**Size**: 1,015 lines (runner.go: 868, schema.go: 147)

### Schema (`schema.go`)

Defines the YAML instruction file structure:

```go
type InstructionFile struct {
    Transition Transition   // from/to version range
    Context    string       // free-form notes
    Steps      []Step       // ordered transformation steps
}

type Step struct {
    Action      string      // action name (dispatch key)
    Description string      // human-readable
    Condition   string      // optional guard expression
    Target      Target      // file(s) + symbol(s)
    SkipIfMissing bool      // graceful degradation
    // ... per-action fields
}
```

### Action Dispatch

The runner maps action names to handler methods:

| Action | Handler | Toolkit Functions Called |
|--------|---------|-------------------------|
| `seal-interface` | `doSealInterface()` | `SealInterface()` |
| `const-to-func` | `doConstToFunc()` | `ConstToFunc()` + `applyFixups()` |
| `const-to-var` | `doConstToVar()` | `ConstToVar()` |
| `retain-const` | `doRetainConst()` | `RetainConst()` |
| `add-field` | `doAddField()` | `AddField()` |
| `struct-to-sealed-interface` | `doStructToSealedInterface()` | 7-step orchestration |
| `functype-to-interface` | `doFuncTypeToInterface()` | `FuncTypeToInterface()` + wrapping |
| `text-fixups` | `doTextFixups()` | Regex/literal string replacement |
| `rewrite-value-to-call` | `doRewriteValueToCall()` | `RewriteValueToCallRecursive()` |
| `const-to-var-in-file` | `doConstToVarInFile()` | `ConstToVarInFile()` |
| `remove-func` | `doRemoveFunc()` | `RemoveFunc()` |
| `remove-method` | `doRemoveMethod()` | `RemoveMethod()` |
| `remove-type` | `doRemoveType()` | `RemoveTypeDecl()` |
| `struct-to-alias` | `doStructToAlias()` | `StructToAlias()` |
| `inject-file` | `doInjectFile()` | `InjectFile()` |
| `rename` | `doRename()` | `RenameIdent()` |
| `unexport` | `doUnexport()` | `UnexportSymbol()` |
| `rename-package-qualifier` | `doRenamePackageQualifier()` | `RenamePackageQualifierRecursive()` |
| `private-field-assertions` | `doPrivateFieldAssertions()` | `AddTypeAssertionForPrivateFields()` |

### Condition Evaluation

Steps can be conditionally skipped:

```yaml
condition: "ClientStream embeds Stream in stream.go"
condition: "file_exists channelz.go"
condition: "file_contains server.go RegisterChannelz"
condition: "not_file_contains dialoptions.go EmptyDialOption"
```

The `evaluateCondition()` method supports:
- `file_exists <filename>`
- `file_contains <filename> <pattern>`
- `not_file_contains <filename> <pattern>`
- `<X> embeds <Y> in <file>`

---

## 4. The YAML Instruction File

**Location**: `instructions/stability-fixes.yaml`
**Size**: 529 lines, 27 action steps

This is the master file encoding all accumulated stability fixes (labeled
Fix A through Q) that are applied at every version transition. Each step
has conditions evaluated against the current source; steps are skipped
when conditions aren't met.

### Fix Catalog

| Fix | Action | What It Does |
|-----|--------|--------------|
| A | `seal-interface` | Seal `Stream` with unexported `privateStream()` |
| D | `const-to-func` | `const Version = "X.Y.Z"` → `func Version() string` |
| F | `functype-to-interface` | `DialOption func(*dialOptions)` → sealed interface |
| G | `functype-to-interface` | `ServerOption func(*options)` → sealed interface |
| H | `text-fixups` | `MethodConfig` field types: value → pointer |
| H2 | `add-field` | Add `Dialer` field to `BalancerConfig` |
| E | `struct-to-sealed-interface` | `ServiceConfig` struct → sealed interface |
| I | `private-field-assertions` | Type assertions for private `ServiceConfig` fields |
| L | `const-to-var` | `PickFirstBalancerName` const → var |
| C | `retain-const` | Keep `SupportPackageIsVersion3` |
| M | `rewrite-value-to-call` | `grpc.Version` → `grpc.Version()` in subpackages |
| N | `const-to-var-in-file` | `pickFirstName` const → var in grpclb |
| O | `remove-method` | Remove public `ChannelzMetric` methods |
| P | `remove-func` | Remove `RegisterChannelz()` |
| Q | `remove-func` + `remove-type` | Remove `WithChannelzParentID` and related types |

Each step includes a `condition` guard so it only applies when the
target symbol actually exists in the current version being processed.

---

## 5. The Patch System

**Location**: `patches/`
**Size**: 28 files across 19 version directories

Patches are version-tagged `.go` files that are copied into the source
tree before the AST toolkit runs. They are cumulative: patches from all
versions ≤ the current version are applied.

### Version Directories

```
patches/
├── v1.2.0/     serviceconfig_compat.go, methodconfig_alias.go,
│               internal/methodconfig/methodconfig.go
├── v1.5.2/     connectivity_compat.go
├── v1.6.0/     grpclb_compat.go
├── v1.8.0/     serviceconfig_compat.go
├── v1.9.0/     balancer_removed_compat.go
├── v1.10.0/    resolver_removed_compat.go
├── v1.12.0/    channelz_adapter.go
├── v1.13.0/    channelz_adapter.go, grpclb_removed_compat.go
├── v1.14.0/    balancer_removed_compat.go, methodconfig_alias.go,
│               resolver_removed_compat.go,
│               internal/methodconfig/methodconfig.go
├── v1.15.0/    channelz_adapter.go
├── v1.22.0/    serviceconfig_compat.go
├── v1.23.0/    waitforhandshake_compat.go
├── v1.25.0/    serviceconfig_compat.go
├── v1.30.0/    balancer_removed_compat.go, grpclb_compat.go,
│               resolver_removed_compat.go, naming/naming.go
├── v1.34.0/    internal/serviceconfig/mc_alias.go
├── v1.46.0/    dialoptions_removed_compat.go
├── v1.60.0/    dialoptions_removed_compat.go
├── v1.63.0/    serviceconfig_compat.go
└── v1.66.0/    sharedbufferpool_compat.go
```

### Patch Patterns

Four recurring patterns:

1. **Sealed interface** — Convert struct to interface with unexported method
   to prevent downstream implementations from breaking:
   ```go
   type ServiceConfig interface {
       privateServiceConfig()
       Methods() map[string]MethodConfig
       LBPolicy() *string
   }
   ```

2. **Deprecated stubs** — Retain removed types/constants as deprecated no-ops:
   ```go
   // Deprecated: moved to internal grpclb handling.
   type AddressType uint8
   const ( Backend AddressType = iota; GRPCLB )
   ```

3. **Adapter types** — Wrap private implementations to satisfy interfaces
   without exposing experimental APIs:
   ```go
   type channelzChannel struct { cc *ClientConn }
   func (c *channelzChannel) ChannelzMetric() *channelz.ChannelInternalMetric { ... }
   ```

4. **Type aliases** — Share type identity between root and internal packages:
   ```go
   type MethodConfig = internalmc.MethodConfig
   ```

### Collision Risk

Patch files with the same filename in different version directories
supersede earlier versions (later version wins). A test in
`patches_test.go` (509 lines) verifies that later patches carry forward
all symbols from earlier patches they replace.

---

## 6. Shell Orchestration

**Location**: `cmd/`
**Size**: 2,243 lines across 14 scripts

### Script Inventory

| Script | Lines | Purpose |
|--------|------:|---------|
| `stablerpc-step.sh` | 447 | Main stepping engine (1 version transition) |
| `stablerpc-advance.sh` | 367 | Detailed version analysis with tier classification |
| `stablerpc-init.sh` | 289 | Initial tree creation from first tag |
| `replay-all.sh` | 175 | Full clean replay of all 172 transitions |
| `stablerpc-check.sh` | 151 | Verification (build, vet, gorelease, imports) |
| `stablerpc-replay.sh` | 134 | Init + advance orchestration with CSV output |
| `detail-results.sh` | 134 | Detailed reporting of incompatible changes |
| `stablerpc-gomod-synth.sh` | 121 | Synthetic go.mod for pre-module grpc-go tags |
| `check-results.sh` | 118 | Results summary (counts by category) |
| `stablerpc-validate.sh` | 115 | Downstream validation (build OTel Collector) |
| `smoke-test.sh` | 94 | Quick validation of ~10 critical transitions |
| `run-replay.sh` | 44 | Background launcher for replay-all.sh |
| `clean-replay.sh` | 28 | Remove all replay artifacts |
| `grpc-search.sh` | 26 | Search grpc-go at specific tag via git grep |

### Key Script: `stablerpc-step.sh`

The core pipeline, executing these steps for each version transition:

1. **Proxy**: Add previous version to local file:// GOPROXY
2. **Extract**: `git archive` grpc-go tag, apply cumulative patches
3. **Bridge**: Create `compat/grpcbridge/` type-alias module for proto type identity
4. **Fixes**: Run `stablerpc-toolkit run instructions/stability-fixes.yaml`
5. **Build**: `go mod tidy && go build ./...`
6. **Commit**: Git commit the transformed source
7. **Verify**: Run `gorelease`, save results

Notable techniques:
- Isolated module cache (`GOMODCACHE=/tmp/stablerpc-replay/modcache`)
- File-based GOPROXY (`GOPROXY=file:///tmp/stablerpc-replay/proxy,direct`)
- Version comparison via `sort -V | head -1 | grep -qx`
- Bridge version detection by stripping replace directives before `go list -m`

### Key Script: `smoke-test.sh`

Tests ~10 critical transitions covering known failure modes:

- v1.0.5→v1.2.0 (ServiceConfig break)
- v1.12.2→v1.13.0 (ChannelzMetric move)
- v1.19.1→v1.20.0 (bridge boundary)
- v1.29.1→v1.30.0 (mass symbol removal)
- v1.78.0→v1.79.0 (near-latest)

Uses an awk state machine to count incompatible changes in gorelease output.

---

## 7. Supporting Infrastructure

### Synthetic go.mod Files

**Location**: `gomod-synth/`
**Count**: 37 versions (v1.0.0 through v1.14.0)

Early grpc-go releases predate Go modules. These provide era-correct
`go.mod` and `go.sum` files for replay. Dependencies were reverse-engineered
from Godep/glide lock files in the original grpc-go tree.

### Results Tracking

**Location**: `results/`

- 139 gorelease result files (`v1.X.Y_to_v1.X.Z.txt`)
- `summary.csv` — machine-readable aggregate
- `replay.log` — timestamped execution log
- `gorelease/` — iteration-specific result directories
- `validate/` — downstream validation outputs

### CLI Entry Point

**Location**: `cmd/stablerpc-toolkit/main.go` (274 lines)

Subcommands:
- `query` — Inspect file (find interfaces, structs, methods, etc.), output JSON
- `seal` — Seal an interface
- `convert` — Convert const declarations
- `run` — Execute a YAML instruction file
- `modzip` — Create module zip files

---

## 8. Regexp and Sed Usage Inventory

A complete catalog of every regexp, sed command, and awk script in the project.

### Shell Scripts: sed Commands

| Script | Pattern | Purpose |
|--------|---------|---------|
| `stablerpc-step.sh` | `s\|google\.golang\.org/grpc\|$MODULE_PATH\|g` | Canonical import rewrite |
| `stablerpc-step.sh` | `s/\.[0-9]*$//` | Strip patch version (v1.2.3 → v1.2) |
| `stablerpc-step.sh` | `/^[[:space:]]*google\.golang\.org\/grpc v0\.0\.0/d` | Delete v0.0.0 from go.mod |
| `stablerpc-step.sh` | `s/[.\/]/\\&/g` | Escape `.` and `/` for regex |
| `stablerpc-step.sh` | `s/protoc-gen-go-grpc/protoc-gen-go-stablerpc/g` | Rename protoc plugin |
| `stablerpc-step.sh` | `/^# ${ESCAPED}$/,/^# ${ESCAPED}\//{ ... }` | Extract root-package gorelease section |
| `stablerpc-step.sh` | `/^# ${ESCAPED}\//,/^# /{ ... }` | Extract subpackage gorelease section |
| `stablerpc-init.sh` | `s\|module $OLD\|module $NEW\|` | Module declaration rewrite |
| `stablerpc-init.sh` | `s\|"$OLD_MODULE"\|"$NEW_MODULE"\|g` | Exact import rewrite |
| `stablerpc-init.sh` | `s\|"$OLD_MODULE/\|"$NEW_MODULE/\|g` | Subpackage import rewrite |
| `stablerpc-init.sh` | `s/const Version = .../func Version() .../` | Version const→func (multi-line sed) |
| `stablerpc-init.sh` | `-E 's/\+ Version\b/+ Version()/g'` | Version call-site rewrite (word boundary) |
| `stablerpc-init.sh` | `s/const grpcUA =/var grpcUA =/g` | grpcUA const→var |

### Shell Scripts: grep Patterns

| Script | Pattern | Purpose |
|--------|---------|---------|
| `stablerpc-step.sh` | `'type ClientConnInterface '` | Detect interface presence |
| `stablerpc-step.sh` | `'envoyproxy\|go-control-plane\|cncf/xds'` | External dep detection |
| `stablerpc-step.sh` | `'SupportPackageIsVersion${v}'` | Proto support version sentinel |
| `stablerpc-init.sh` | `-rl 'const Version'` | Find Version constant file |
| `stablerpc-init.sh` | `-oP '"[^"]*"'` | Extract quoted string (Perl regex) |
| `stablerpc-advance.sh` | `-E '^\s*(func\|type\|const\|var )[A-Z]'` | Exported symbol detection |
| `smoke-test.sh` | `'cannot find module\|invalid version'` | Analysis failure detection |
| `check-results.sh` | `'^# diagnostics'` + `'!^# go.stablerpc.io'` | Distinguish failure modes |

### Shell Scripts: awk Scripts

| Script | Purpose |
|--------|---------|
| `smoke-test.sh` | State machine counting root-package incompatible changes |
| `stablerpc-advance.sh` | Extract incompatible change sections from gorelease |
| `stablerpc-replay.sh` | CSV formatting of tier change counts |

### Go Toolkit: regexp Usage

| File | Pattern Context | Purpose |
|------|----------------|---------|
| `struct_to_iface.go` | `FieldAccessToMethodCallInDir()` | `.Field` → `.Method()` across files |
| `struct_to_iface.go` | `RemoveAddressOfInDir()` | `&varName` → `varName` with word boundaries |
| `rewrite_calls.go` | (none — pure AST) | — |
| `runner.go` | `doTextFixups()` with `regex: true` | User-specified regex replacements |

### Go Toolkit: string-based Transformations

| File | Function | Operation |
|------|----------|-----------|
| `struct_to_iface.go` | `RemovePointerToTypeInDir()` | `*TypeName` → `TypeName` via `strings.ReplaceAll` |
| `struct_to_iface.go` | `RenameStructLiteralInDir()` | `OldType{` → `NewType{` via `strings.ReplaceAll` |
| `inject.go` | `InjectFile()` | Import path replacement via `strings.ReplaceAll` |
| `transform.go` | `RewriteImports()` | Import path string manipulation with quote trimming |

---

## 9. AST vs Text: Where Each Is Used

The toolkit makes a deliberate choice between AST-based and text-based
transformations depending on context.

### AST-Based (Precise, Single-File)

Used when correctness requires understanding Go syntax:

- Sealing interfaces (adding methods to interface + struct declarations)
- Const→func/var conversion (building `ast.ReturnStmt`, `ast.FuncDecl`)
- Function type→interface conversion (creating adapter structs, constructors)
- Wrapping value references in function calls (`astutil.Apply` with cursor)
- Import management (`astutil.AddImport`, `astutil.AddNamedImport`)
- Declaration removal (filtering `ast.GenDecl.Specs`)
- Struct→alias relocation (moving declarations between packages)

### Text-Based (Bulk, Cross-File)

Used for simple, mechanical replacements across many files:

- `*TypeName` → `TypeName` (pointer removal)
- `&varName` → `varName` (address-of removal)
- `.Field` → `.Method()` (field→method call rewrite)
- `OldType{` → `NewType{` (struct literal renaming)
- Import path replacement in injected files
- Text fixups specified in YAML (both literal and regex)

### Shell-Based (Non-Go Text)

Used for operations on non-Go files or bulk source manipulation:

- Import rewriting across entire directory trees (`sed -i`)
- go.mod module path rewriting
- gorelease output section extraction
- Version constant manipulation in init script

### Rationale

The hybrid approach is intentional. AST tools are preferred for
correctness-sensitive operations but they have limitations:

1. `go/parser` requires valid Go — patch files with undefined types fail to parse
2. `astutil.Apply` positions become inconsistent after mutations
3. Cross-file AST operations require parsing every file (slow for simple substitutions)
4. Some changes are too simple to warrant AST overhead (`strings.ReplaceAll` suffices)

Text operations are used only when the replacement is unambiguous
(e.g., `*ServiceConfig` only ever means the pointer to that type).

---

## 10. Strengths

**Determinism**: The YAML instruction file makes the entire transformation
reproducible. Given the same grpc-go tag and instruction file, the output
is identical. Every decision is recorded and auditable.

**Composability**: Each toolkit function does one thing. Complex operations
like `struct-to-sealed-interface` are built by composing 7 simpler operations
in the runner. New fix patterns can be added by composing existing primitives.

**Condition guards**: Every YAML step can be conditionally skipped based on
file existence, content, or interface embedding. This lets one instruction
file cover all 172 versions without version-specific branching.

**Idempotency**: Most operations check for prior application (e.g.,
`FindMethodDecl()` before adding a seal method). Re-running is safe.

**Test coverage**: `patches_test.go` (509 lines) catches patch filename
collisions — a recurring bug where later versions silently overwrite
earlier patches. `toolkit_test.go` (305 lines) tests core transformations.

**Isolation**: Replay uses isolated `GOMODCACHE` and file-based `GOPROXY`,
never touching `~/go`. Clean state is guaranteed by `clean-replay.sh`.

**Convergence tracking**: Results are persisted to `results/`, enabling
diff-based regression detection between iterations.

---

## 11. Weaknesses and Risks

### Text Transformations in the Toolkit

Several toolkit functions use `strings.ReplaceAll` or `regexp` for
operations that could theoretically produce false positives:

- `RemovePointerToTypeInDir()` replaces `*TypeName` everywhere in file text,
  including comments and string literals
- `RenameStructLiteralInDir()` replaces `OldType{` which could match
  inside comments
- `FieldAccessToMethodCallInDir()` uses regex but doesn't parse scope

These are acceptable today because the target symbols (`ServiceConfig`,
`ChannelzMetric`) are distinctive enough to avoid false matches. But they
would be fragile if applied to common names.

### Shell Script sed Operations

The init script's Version const→func conversion uses multi-line `sed`
replacement that embeds `\n` in the replacement string. This is
shell-specific and fragile:

```bash
sed -i "s|const Version = $CURRENT_VERSION|// version holds...\nvar version = ...\n\n// Version returns...\nfunc Version() string { return version }|"
```

This duplicates logic that exists in the AST toolkit's `ConstToFunc()`.
The init script predates the toolkit and has not been updated to use it.

### Import Rewriting via sed

The canonical import rewrite (`sed -i "s|google.golang.org/grpc|...|g"`)
runs on raw file text without understanding Go syntax. It would incorrectly
rewrite occurrences in string literals or comments that contain the import
path. In practice this hasn't caused issues because grpc-go source doesn't
contain such strings, but it's a latent risk.

### Gorelease Output Parsing

The scripts extract incompatible-change sections from gorelease output
using sed address ranges and shell state machines. This parsing is coupled
to the exact output format of gorelease. A format change would silently
produce wrong counts.

### No Integration Test for Full Pipeline

Individual toolkit functions are tested, but there's no end-to-end test
that runs the full pipeline (extract → patch → toolkit → build → verify)
on a known input and checks for expected output. The smoke test partially
fills this role but doesn't assert specific content.

### Patch Filename Collision Potential

When patches from different versions share the same filename, the later
version's file silently replaces the earlier one. The test catches missing
symbols but relies on manual curation of expected symbol sets.

---

## 12. Recommendations

### Short Term

1. **Migrate init-script sed to toolkit**: The `stablerpc-init.sh` Version
   const→func conversion should call `stablerpc-toolkit convert` instead
   of using multi-line sed. The AST-based version is already tested and
   more robust.

2. **Add gorelease output format test**: A simple test that parses a
   known gorelease output file and asserts expected counts would catch
   format changes early.

3. **Guard text replacements**: For `RemovePointerToTypeInDir()` and similar,
   add a pre-check that the replacement count matches expectations, logging
   a warning on unexpected counts.

### Medium Term

4. **End-to-end snapshot test**: Run the full pipeline on 2-3 known
   transitions and compare output against committed snapshots. This catches
   regressions in the interaction between patches, YAML instructions, and
   toolkit.

5. **Unify import rewriting**: Replace the shell `sed` import rewrite with
   a toolkit command that uses `go/ast` import declarations. This eliminates
   the false-positive risk from string-literal matches.

6. **Structured gorelease parsing**: Parse gorelease output in Go (not shell
   sed/awk) and emit structured results. This would make results analysis
   more reliable and enable richer reporting.

### Long Term

7. **Semantic intent descriptions**: Replace static patch files with
   semantic intent descriptions (per the iteration 11 direction). The
   toolkit would generate patch code from intents like "preserve type
   identity for MethodConfig" rather than maintaining static `.go` files
   that collide and go stale.

8. **Language server integration**: Use `go/types` for type-checked
   transformations. Currently the toolkit operates on untyped ASTs, which
   is why some cross-file operations fall back to text. Type information
   would enable precise cross-file renaming and call-site detection.

---

## Appendix: Line Count Summary

| Category | Files | Lines |
|----------|------:|------:|
| Go toolkit (`toolkit/*.go`, non-test) | 9 | 2,139 |
| Go tests (`toolkit/*_test.go`) | 2 | 814 |
| Go runner (`runner/*.go`) | 2 | 1,015 |
| Go CLI (`main.go`) | 1 | 274 |
| **Go total** | **14** | **4,242** |
| Shell scripts (`cmd/*.sh`) | 14 | 2,243 |
| YAML instructions | 1 | 529 |
| Patch files (`.go`) | 28 | — |
| Synthetic go.mod/go.sum | 74 | — |
| **Total tooling** | **131** | **~7,000+** |
