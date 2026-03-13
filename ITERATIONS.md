# stablerpc-go Iteration Log

This document records each pass of the iterative replay process.
Each iteration replays all grpc-go releases (v1.0.5 → v1.79.1)
through `stablerpc-step.sh`, applies accumulated fixes, and runs
`gorelease` to validate that no incompatible changes remain in the
root package. The goal is convergence: zero root-package breaks.

---

## Iteration 1 — Baseline (Sessions 1–7)

**Scope**: v1.0.5 → v1.79.1 (172 transitions, 173 tags)

**Infrastructure built**:
- `cmd/stablerpc-step.sh`: core automation (extract grpc-go, rewrite
  imports, apply patches, build, run gorelease)
- `cmd/replay-all.sh`: driver that runs stablerpc-step.sh for every
  consecutive tag pair
- `gomod-synth/`: synthetic go.mod generation for versions predating
  grpc-go's own go.mod
- `/tmp/mkmodzip.go`: custom tool to create Go module zip files for
  a local GOPROXY
- `/tmp/gorelease-proxy/`: local proxy directory structure
- `patches/`: version-layered .go compat files (13 directories,
  v1.2.0 through v1.63.0)

**Fixes developed (A–K)**:
- Fix A: Seal deprecated Stream interface (ClientStream/ServerStream)
- Fix B: GetServiceInfoV1 wrapper
- Fix C: SupportPackageIsVersion3 retention
- Fix D: Version const → func
- Fix E: ServiceConfig struct → sealed interface
- Fix F: DialOption func → interface
- Fix G: ServerOption func → interface
- Fix H: MethodConfig pointer fields
- Fix I: BalancerConfig Dialer field
- Fix J: ChannelzMetric/RegisterChannelz retention
- Fix K: WithWaitForHandshake retention

**Result**: 172/172 CLEAN — but **this was a false positive**.

**Critical bug discovered**: `mkmodzip.go` included nested `go.mod`
files in the module zip, violating Go module zip spec. For all
versions v1.25.0+ (where grpc-go became multi-module), gorelease
could not unzip the base version and produced error output instead
of API comparison. The script interpreted "no incompatible changes
in output" as CLEAN. **Only 54 of 172 transitions were genuinely
validated.**

---

## Iteration 2 — Real Baseline (Session 8–10)

**Bug fix**: Rewrote `mkmodzip.go` to pre-scan for nested `go.mod`
files and exclude those subtrees from the zip.

**Result**: 172/172 transitions completed, **7 root-package
incompatible transitions** revealed:

| # | Transition | Root-Package Breaks |
|---|---|---|
| 1 | v1.29.1 → v1.30.0 | 11 symbols: Balancer, Address, BalancerConfig, BalancerGetOptions, RoundRobin, WithBalancer, AddressType, AddrMetadataGRPCLB, Backend, GRPCLB, NewGRPCLBBalancer |
| 2 | v1.33.3 → v1.34.0 | MethodConfig type identity change (moved to internal/serviceconfig) |
| 3 | v1.45.0 → v1.46.0 | WithBalancerName removed; WithChannelzParentID signature changed (int64 → *channelz.Identifier) |
| 4 | v1.59.0 → v1.60.0 | WithServiceConfig removed |
| 5 | v1.62.2 → v1.63.0 | WithChannelzParentID signature changed (*Identifier → Identifier) |
| 6 | v1.64.1 → v1.65.0 | PickFirstBalancerName const → var |
| 7 | v1.65.1 → v1.66.0 | 4 symbols: SharedBufferPool, NewSharedBufferPool, RecvBufferPool, WithRecvBufferPool |

**Analysis of the 7 breaks**: Categorized into two classes:

1. **Removals** (17 symbols, 4 transitions): symbols that upstream
   permanently deleted. These never should have been in the stable
   root package.

2. **Signature changes** (3 transitions): symbols that remain but
   changed type. These need compat wrappers in the root package.

---

## Iteration 3 — AST Toolkit (Session 11, interrupted)

**Key change**: Built a Go AST toolkit (`cmd/stablerpc-toolkit/`) and runner
to replace sed/Python regex transforms. Session was interrupted by machine
reboot before completing integration and replay.

---

## Iteration 4 — Toolkit Integration + Full Convergence (Session 12)

**Key change**: Replaced 678 lines of sed/Python regex in `stablerpc-step.sh`
with a proper Go AST toolkit (`cmd/stablerpc-toolkit/`) driven by a single
YAML instruction file (`instructions/stability-fixes.yaml`).

**Architecture implemented** (from AGENT_DESIGN.md):

- **Layer 2 — AST Toolkit** (`cmd/stablerpc-toolkit/toolkit/`):
  - `FuncTypeToInterface`: converts func type decls to interfaces with
    adapter pattern, wraps func literals via `astutil.Apply`
  - `StructToSealedInterface`: renames struct, unexports fields, with
    cross-file text-based helpers for pointer removal, field-to-method
    rewrites, struct literal renaming
  - `SealInterface`, `ConstToFunc`, `ConstToVar`, `RetainConst`,
    `AddField`, `InjectFile`, `RenameDecl`
  - `WriteFile`: print→reparse→format pipeline (solves AST position
    corruption from `astutil.Apply` + `cursor.Replace`)
  - `modzip` subcommand using `golang.org/x/mod/zip` for GOPROXY zips

- **Layer 3 — Runner** (`cmd/stablerpc-toolkit/runner/`):
  - Condition evaluator: `file_exists`, `file_contains`,
    `not_file_contains`, `embeds-in-file`
  - `skip_if_missing` for graceful degradation
  - Text-fixups with regex support (`regex: true` in YAML)
  - Private field type assertions for struct-to-interface conversions

- **Instruction file** (`instructions/stability-fixes.yaml`):
  - Single master file with conditions (not per-transition files)
  - 11 steps encoding Fix A through L
  - Each step self-gates via conditions evaluated against source

**Major bugs fixed during development**:

1. AST position corruption (U+0084 bytes) — `clearPositions()` failed,
   solved with print→reparse→format pipeline
2. `paramVarName` toLower on already-lowercase chars produced control chars
3. `StructToSealedInterface` over-renaming (all idents → only composite lits)
4. Field rename over-renaming (all `Methods` idents → only struct field decl)
5. Text-fixup substring collisions (`sc.LB` inside `cc.sc.LBPolicy()`)
6. ServiceConfig `LB` type evolution (`Balancer` → `*string` at v1.8.0)
7. Pointer receiver mismatch (`serviceConfigImpl{}` value vs pointer interface)
8. ChannelzMetric unexport breaks `channelz.Channel` interface (disabled Fix I)
9. ServiceConfig type assertion method access at v1.34.0+ (`.Methods` → `.Methods()`)
10. Missing `mkmodzip.go` (recreated as toolkit subcommand)

**Fixes disabled** (deferred to iteration 4):
- Fix I (ChannelzMetric/RegisterChannelz unexport) — breaks `channelz.Channel`
  interface. These EXPERIMENTAL symbols are candidates for v0.x relocation.

**Result**: **172/172 transitions, 0 failures, 0 root-package incompatible
changes.** Reduced from 7 incompatible transitions in iteration 2 to zero.

**Script reduction**: `stablerpc-step.sh` went from 862 lines to 206 lines
(76% reduction).

---

## Iteration 5 — Subpackage Stability (in progress)

**Objective**: Expand the stability guarantee from the root package to
all public subpackages. Iteration 4 achieved 0 root-package breaks
across 172 transitions, but gorelease output for subpackages was not
inspected. This iteration widens the lens.

**Approach**:
1. Modify `stablerpc-step.sh` and `replay-all.sh` to parse gorelease
   output for ALL public subpackage sections (not just root)
2. Run full 172-transition replay
3. Catalog all subpackage incompatible changes
4. Fix them — using the existing AST toolkit + instruction system
5. Re-run until convergence: 0 incompatible changes in any public
   subpackage across all 172 transitions

**Initial findings** (from partial replay of 74/172 transitions):

Subpackage build errors fell into 3 classes:

1. **Self-inflicted: `grpc.Version` as value** (132 transitions before fix)
   - Our Fix D (`const Version` → `func Version()`) breaks subpackages
     that use `grpc.Version` as a string value
   - **Fixed**: New `rewrite-value-to-call` action (Fix M) uses AST
     analysis (`astutil.Apply`) to find all `SelectorExpr` references
     to `grpc.Version` and wrap non-call uses in `CallExpr`. Recursive
     across entire source tree. No regexps.
   - Bug found during fix: `importAlias()` defaulted to last path
     element (`stablerpc-go`) instead of the actual Go package name
     (`grpc`). Fixed by adding explicit `pkg_name` parameter.

2. **Self-inflicted: `PickFirstBalancerName` in const context** (93 transitions before fix)
   - Our Fix L (`const` → `var`) breaks `balancer/grpclb/grpclb_config.go`
     which uses it in a `const()` block
   - **Fixed**: New `const-to-var-in-file` action (Fix N) uses AST to
     convert the containing `const` decl to `var` in that specific file.

3. **Protobuf type mismatch** (1 transition, `balancer/xds/`)
   - `*types.Struct` vs `*structpb.Struct` — protobuf API evolution,
     not caused by our transforms. Pre-existing in grpc-go.

4. **Module identity mismatch** (observed in iteration 4 results,
   persists but not yet fully scoped)
   - Subpackages like `admin/test/`, `orca/`, `xds/` import upstream
     protobuf-generated gRPC code (`google.golang.org/grpc`). Our
     rewritten types (`github.com/jmacd/stablerpc-go.Server`) don't
     match the upstream types (`google.golang.org/grpc.Server`).
   - This is a fundamental **module identity** problem: protobuf
     stubs are generated against the upstream module path, but our
     module uses a different path.
   - **Not yet fixed**. This may require either:
     (a) Rewriting protobuf-generated code to use our module path
     (b) Accepting that these subpackages are internal/non-public
     (c) Using a v2.x module that can own its own protobuf stubs
   - Under study.

**Toolkit improvements in this iteration**:

- `RewriteValueToCall` / `RewriteValueToCallRecursive`: AST-based
  transform that finds `pkg.Symbol` selector expressions and wraps
  them in `CallExpr` when not already a function call. Uses
  `astutil.Apply` with parent-node inspection.

- `ConstToVarInFile`: Targeted const→var conversion in a specific
  subpackage file.

- `importAlias(gf, importPath, pkgName)`: Resolves the local alias
  for an import, using the declared Go package name rather than
  guessing from the import path.

- Runner: new actions `rewrite-value-to-call` and `const-to-var-in-file`
  with `recursive` and `pkg_name` parameters.

- Reporting: `stablerpc-step.sh` and `replay-all.sh` now surface
  subpackage build errors and incompatible changes alongside root
  package results.

**Public subpackages to monitor**:
`attributes`, `backoff`, `balancer`, `channelz`, `codes`,
`connectivity`, `credentials`, `encoding`, `grpclog`, `health`,
`keepalive`, `mem`, `metadata`, `peer`, `resolver`, `serviceconfig`,
`stats`, `status`, `tap` (and nested subpackages as they appear)

**Not monitored** (internal/test/tooling):
`internal`, `benchmark`, `interop`, `test`, `testdata`,
`cmd/protoc-gen-go-grpc`

---

## Iteration Process (repeatable)

Each iteration follows these steps:

1. **Clean slate**: `rm -rf output/`, `git init` in output/
2. **Replay**: `bash cmd/replay-all.sh` — runs stablerpc-step.sh
   for all 172 transitions
3. **Inspect results**: check `results/gorelease/` for incompatible
   changes across all public packages (root + subpackages)
4. **Analyze breaks**: categorize each break (removal vs. change,
   root vs. subpackage)
5. **Design fixes**: choose technique from PLAYBOOK.md
6. **Implement fixes**: modify instructions, patches, or toolkit
7. **Re-run replay**: go to step 1

Convergence is reached when step 3 finds zero incompatible changes
in any public package across all 172 transitions.
