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

## Iteration 3 — AST Toolkit + Full Convergence (Session 11–12)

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

## Iteration 4 — v0.x Module Structure (not started)

**Key design decision**: Symbols that were eventually removed from
grpc-go's root package should never enter our v1.x API surface.
Instead of creating deprecated compat stubs that later need removal
(causing the same break), we proactively relocate them into v0.x
submodules from the start. This uses hindsight: we know which
symbols survive and which don't.

**v0.x module layout** (x-prefix convention from OTel Collector):

- `balancer/xbalancer/` (v0.x) — Balancer, Address, BalancerConfig,
  BalancerGetOptions, RoundRobin, WithBalancer, WithBalancerName,
  NewGRPCLBBalancer. Old balancer API, replaced by `balancer/`.

- `naming/xnaming/` (v0.x) — AddressType, Backend, GRPCLB,
  AddrMetadataGRPCLB. Naming-adjacent types, replaced by `resolver/`.

- `xgrpc/` (v0.x blanket) — WithServiceConfig (channel-based,
  replaced by WithDefaultServiceConfig), SharedBufferPool,
  NewSharedBufferPool, RecvBufferPool, WithRecvBufferPool (replaced
  by `mem.BufferPool`). Root-package orphans with no natural parent.

**Signature changes** (remain in stable root, need compat fixes):

- MethodConfig type identity (v1.34.0) — type alias fix
- WithChannelzParentID (v1.46.0, v1.63.0) — compat wrapper
- PickFirstBalancerName const → var (v1.65.0) — inline transform

**OTel validation**: None of the 17 removed symbols or 3 changed-
signature symbols are used by any of the 5 OTel Go repositories
(opentelemetry-go, opentelemetry-go-contrib, opentelemetry-collector,
opentelemetry-collector-contrib). The v0.x modules exist for
completeness and non-OTel consumers.

**Process for this iteration**:
1. Add v0.x module infrastructure to stablerpc-step.sh
2. Implement proactive symbol relocation for removals
3. Implement compat fixes for signature changes
4. Re-run full replay
5. Validate convergence: 0 root-package breaks

---

## Iteration Process (repeatable)

Each iteration follows these steps:

1. **Clean slate**: `rm -rf output/`, `git init` in output/
2. **Replay**: `bash cmd/replay-all.sh` — runs stablerpc-step.sh
   for all 172 transitions
3. **Inspect results**: check `results/gorelease/` for root-package
   incompatible changes
4. **Analyze breaks**: categorize each break (removal vs. change,
   root vs. subpackage)
5. **Design fixes**: choose technique from PLAYBOOK.md
6. **Implement fixes**: modify stablerpc-step.sh and/or patches/
7. **Re-run replay**: go to step 1

Convergence is reached when step 3 finds zero root-package
incompatible changes across all 172 transitions.
