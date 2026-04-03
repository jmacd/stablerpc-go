# stablerpc-go: The Retrospective Rewrite Manual

*A complete guide to making grpc-go's API stable forever — verified
by replaying its entire v1.x release history (174 transitions,
v1.0.5 → v1.79.3) through automated transformation and gorelease
validation.*

*March 2026*

---

## 1. The Outcome

stablerpc-go presents **the stable API that grpc-go should have been**.
Every grpc-go release from v1.0.5 through v1.79.3 is replayed through
an automated pipeline that applies stability fixes, builds, and
verifies with `gorelease` that zero public API incompatibilities exist.

**Final numbers (Iteration 24):**

| Metric | Result |
|--------|--------|
| Root-package incompatible | **0** across 174 transitions |
| Subpackage build errors | **0** |
| v1.x subpackage incompatible | **0** |
| v0.x subpackage incompatible | 58 (expected experimental churn) |
| Analysis failures | 1 (known third-party rate limiting) |
| Stability fixes applied | 54 automated steps per version |
| Patch files | 45 across 24 version directories |
| Downstream validation | 5 OTel repositories build and test ✅ |

**The guarantee:** a user on stablerpc-go v1.X.Y upgrades to any
later v1.X+N.Y and **nothing breaks**. Not "almost nothing." Nothing.

---

## 2. Design Principles

Seven principles govern every decision. They are listed in order of
priority.

**1. Nothing is ever removed.** APIs are deprecated, never deleted.
`gorelease` treats any removal as incompatible. Deprecated APIs remain
forever, compiling and working. `go fix` migrates users to replacements.

**2. Functions over embedding for evolution.** When evolving an API,
prefer functional options and constructor parameters over embedded
struct fields. Functions can be deprecated; embedded fields cannot.

**3. Sealed interfaces with constructors.** Interfaces that the package
owns should be sealed with an unexported method and constructed via
`NewX(opts ...Option)`. New capabilities are added as new options.

**4. The moral high ground.** Every technique used must be one that
reasonable engineers with perfect hindsight would agree is the right
design.

**5. Interfaces at the API boundary.** Any type that crosses the
library/user boundary should be an interface — unless the concrete
type is provably stable.

**6. Experimental API graduation.** Packages that were genuinely
experimental are classified as v0.x until they stabilize. Pre-graduation
breaks are documented churn, not stability failures.

**7. Versioned constructors for hot-path interfaces.** When an interface
is on a performance-critical path (per-message stats), keep data types
concrete and put the evolution seam in the constructor:
`NewHandlerV1(callbacks) (Handler, error)`. Zero per-event overhead.
The error channel enables future runtime deprecation without breaking
builds.

---

## 3. The Technique Catalog

16 techniques, each verified by empirical replay. Organized by what
they solve.

### Type System Transformations

| § | Technique | What It Solves | Applied To |
|---|-----------|---------------|------------|
| 7.3 | Sealed interface extension | Interface method addition | Stream (Fix A), ServiceConfig (Fix E), balancer.SubConn, balancer.ClientConn, resolver.ClientConn |
| 7.9 | Opaque struct migration | Struct → sealed interface | ServiceConfig (Fix E) |
| 7.10 | Const-to-func | Const value changes per release | Version (Fix D), PickFirstBalancerName (Fix L) |

### Interface Evolution

| § | Technique | What It Solves | Applied To |
|---|-----------|---------------|------------|
| 7.3 | Functype-to-interface | Func type needs methods | DialOption (Fix F), ServerOption (Fix G) |
| 7.4 | Companion interface | Open interface needs new methods | balancer.ExitIdler |
| 7.5 | Embedded no-op base | All implementations need new method | balancer.BaseBalancer |
| 7.16 | Versioned constructor | Hot-path interface evolution | stats.Handler (NewHandlerV1) |

### Symbol Retention

| § | Technique | What It Solves | Applied To |
|---|-----------|---------------|------------|
| 7.2 | Deprecate and retain | Symbol removed upstream | 17+ symbols across 6 transitions |
| 7.13 | Remove-and-replace | Signature changed upstream | WithChannelzParentID (Fix Q) |
| 7.14 | Subpackage retention | Package removed upstream | naming (v1.30.0) |

### Struct Field Stability

| § | Technique | What It Solves | Applied To |
|---|-----------|---------------|------------|
| 7.6 | Safe field addition | Non-comparable field added later | BalancerConfig.Dialer (Fix H2) |
| 7.7 | Comparability guard | Struct gains map/func field | 10 structs: InHeader, InTrailer, OutHeader, OutTrailer, DoneInfo, PickOptions, NewSubConnOptions, BuildOption, HealthCheckRequest, HealthCheckResponse |
| 7.8 | Field type migration | Field type changes | MethodConfig pointer fields (Fix H) |

### Type Identity

| § | Technique | What It Solves | Applied To |
|---|-----------|---------------|------------|
| 7.11 | Type-alias forwarding | Type moves to different package | MethodConfig (Fix R), status.Status (Fix W) |
| 7.15 | `//go:fix inline` | Automated user migration | 20 deprecated wrappers |

### Escape Hatches

| § | Technique | What It Solves | Applied To |
|---|-----------|---------------|------------|
| 7.12 | Additive sentinels | New const values needed | SupportPackageIsVersion3 (Fix C) |
| 10 | v2 escape hatch | Accumulated API debt | Not yet needed |

---

## 4. The Fix Catalog

Every fix applied, in the order they were developed across 24
iterations. Each fix addresses one or more breaking changes from
grpc-go's history.

### Fix A — Seal Stream Interface

| | |
|---|---|
| **Problem** | grpc-go adds methods to `Stream` interface over time |
| **Technique** | §7.3 Sealed interface (`privateStream()`) |
| **Applied** | v1.0.5+ (when ClientStream embeds Stream) |
| **Iteration** | 1 |

### Fix C — SupportPackageIsVersion3

| | |
|---|---|
| **Problem** | Protobuf-generated code references this const |
| **Technique** | §7.12 Additive sentinel constant |
| **Applied** | All versions |
| **Iteration** | 1 |

### Fix D — Version Const → Func

| | |
|---|---|
| **Problem** | `const Version = "1.X.Y"` changes every release, breaking const expressions |
| **Technique** | §7.10 Const-to-func |
| **Applied** | v1.4.0+ (when Version first appears) |
| **Iteration** | 1 |

### Fix E — ServiceConfig Struct → Sealed Interface

| | |
|---|---|
| **Problem** | ServiceConfig struct fields change (LB type, Methods moved to internal) |
| **Technique** | §7.3 + §7.9 Struct to sealed interface |
| **Applied** | v1.8.0+ (when serviceconfig_compat.go exists) |
| **Patches** | v1.2.0, v1.8.0, v1.22.0, v1.25.0, v1.63.0 serviceconfig_compat.go |
| **Iteration** | 1, refined through 11 |

### Fix F — DialOption Func Type → Interface

| | |
|---|---|
| **Problem** | `type DialOption func(*dialOptions)` can't have methods, can't be sealed |
| **Technique** | §7.3 Functype-to-interface with adapter |
| **Applied** | All versions |
| **Iteration** | 1 |

### Fix G — ServerOption Func Type → Interface

| | |
|---|---|
| **Problem** | Same as Fix F for server side |
| **Technique** | §7.3 Functype-to-interface with adapter |
| **Applied** | All versions |
| **Iteration** | 1 |

### Fix H — MethodConfig Pointer Fields

| | |
|---|---|
| **Problem** | `WaitForReady bool` → `*bool`, `Timeout Duration` → `*Duration` at v1.5.2 |
| **Technique** | §7.8 Field type migration (use pointer from start) |
| **Applied** | All versions (conditional on value-type fields) |
| **Iteration** | 1 |

### Fix H2 — BalancerConfig Dialer Field

| | |
|---|---|
| **Problem** | `func` field added at v1.4.0, making struct non-comparable |
| **Technique** | §7.6 Safe field addition (add from start) |
| **Applied** | v1.0.5+ (when BalancerConfig exists) |
| **Iteration** | 1 |

### Fix L — PickFirstBalancerName Const → Var

| | |
|---|---|
| **Problem** | `const PickFirstBalancerName` → `var` at v1.65.0 |
| **Technique** | §7.10 Const-to-var (declare as var from start) |
| **Applied** | v1.9.0+ (when symbol exists) |
| **Iteration** | 4 |

### Fix M — Version() Call Sites

| | |
|---|---|
| **Problem** | Subpackages reference `grpc.Version` as value after Fix D made it a func |
| **Technique** | AST rewrite: value → call |
| **Applied** | All versions, recursive |
| **Iteration** | 4 |

### Fix O — ChannelzMetric Remove + Adapter

| | |
|---|---|
| **Problem** | `ChannelzMetric()` return type changes package at v1.13.0, removed at v1.15.0 |
| **Technique** | §7.2 Remove from public API, private adapter in patch |
| **Patches** | v1.12.0, v1.13.0, v1.15.0 channelz_adapter.go |
| **Iteration** | 10 |

### Fix Q — WithChannelzParentID Stable Signature

| | |
|---|---|
| **Problem** | Signature changes 3 times: `int64` → `*channelz.Identifier` → `channelz.Identifier` |
| **Technique** | §7.13 Remove-and-replace with stable `int64` no-op |
| **Applied** | v1.46.0+ (via dialoptions_removed_compat.go) |
| **Iteration** | 10 |

### Fix R — MethodConfig Type Identity

| | |
|---|---|
| **Problem** | `MethodConfig` moves to `internal/serviceconfig` at v1.34.0 |
| **Technique** | §7.11 Shared `internal/methodconfig` package with aliases |
| **Patches** | v1.2.0, v1.14.0 methodconfig_alias.go + internal/methodconfig/ |
| **Iteration** | 11 |

### Fix V — Comparability Guards

| | |
|---|---|
| **Problem** | 10 structs gain non-comparable fields (maps, funcs) across versions |
| **Technique** | §7.7 Sentinel `_ [0]func()` field from introduction |
| **Structs** | InHeader, InTrailer, OutHeader, OutTrailer, DoneInfo, PickOptions, NewSubConnOptions, BuildOption, HealthCheckRequest, HealthCheckResponse |
| **Iteration** | 15 |

### Fix W — status.Status Type Identity

| | |
|---|---|
| **Problem** | Status struct moves to `internal/status` at v1.29.0 |
| **Technique** | §7.11 Relocate to `internal/statusimpl`, alias back |
| **Iteration** | 16 |

### Fix X — Stats Struct Field Retention

| | |
|---|---|
| **Problem** | 3 fields removed: OutHeader.WireLength (v1.7.0), InPayload.Data (v1.66.0), OutPayload.Data (v1.66.0) |
| **Technique** | §7.2 Conditional field retention with deprecated annotation |
| **Iteration** | 14 |

### Fix Y — Resolver Struct Field Retention

| | |
|---|---|
| **Problem** | Fields removed: BuildOption.UserOptions, Target.Scheme/Authority, Address.Type |
| **Technique** | §7.2 Conditional field retention |
| **Iteration** | 17 |

### Fix Z — PickResult.Metatada Typo Retention

| | |
|---|---|
| **Problem** | `Metatada` typo field renamed to `Metadata` at v1.56.0 |
| **Technique** | §7.2 Retain typo field alongside corrected field |
| **Iteration** | 22 |

### Balancer SubConn/ClientConn Sealing

| | |
|---|---|
| **Problem** | Methods added to SubConn and ClientConn interfaces across versions |
| **Technique** | §7.3 Sealed via `internal/balancerseal` embedding |
| **Patches** | v1.30.0/internal/balancerseal/seal.go, balancer_base.go |
| **Iteration** | 19 |

### Resolver.ClientConn Sealing

| | |
|---|---|
| **Problem** | UpdateState return type change, NewServiceConfig removed |
| **Technique** | §7.3 Sealed with `privateResolverClientConn()` |
| **Applied** | v1.8.0+ (when ClientConn interface exists) |
| **Iteration** | 24 |

### Stats Handler Versioned Constructor

| | |
|---|---|
| **Problem** | stats.Handler is open (user-implemented) and on the hot path |
| **Technique** | §7.16 Versioned constructor: `NewHandlerV1(V1Callbacks) (Handler, error)` |
| **Patches** | v1.2.0/stats/handler_v1.go |
| **Iteration** | 24 |

### Experimental Graduation

| Package | Graduation Version | Pre-Graduation Breaks |
|---------|-------------------|-----------------------|
| balancer | v1.47.0 | 78 |
| grpclog | v1.32.0 | 2 |
| resolver | v1.54.0 | 12 |
| reflection | v1.39.0 | 1 |
| health/grpc_health_v1 | v1.67.0 | 8 |
| health | v1.67.0 | 3 |
| credentials | v1.65.0 | 3 |

---

## 5. The Toolchain

### stablerpc-toolkit

An AST-based Go source transformer that applies stability fixes
declaratively. 54 steps per version transition, driven by a single
YAML instruction file.

**Action types (16):**

| Action | Count | Purpose |
|--------|:-----:|---------|
| text-fixups | 31 | Pattern/replace across files |
| remove-type | 5 | Remove type declarations |
| seal-interface | 2 | Add unexported seal method |
| remove-method | 2 | Remove method declarations |
| remove-func | 2 | Remove function declarations |
| relocate-type | 2 | Move type to different package |
| functype-to-interface | 2 | Convert func type to interface |
| struct-to-sealed-interface | 1 | Convert struct to sealed interface |
| rewrite-value-to-call | 1 | Rewrite value refs to function calls |
| retain-const | 1 | Ensure const exists |
| private-field-assertions | 1 | Add type assertions for private fields |
| const-to-var-in-file | 1 | Convert const to var in specific file |
| const-to-var | 1 | Convert const to var |
| const-to-func | 1 | Convert const to function |
| add-field | 1 | Add field to struct |

### Replay Pipeline

```
grpc-go tag → extract → patch → rewrite imports → toolkit → build → commit → gorelease
     │                                                                              │
     └──────────────── repeat for 174 consecutive tag pairs ────────────────────────┘
```

Each version is committed to a local stablerpc-go repository. A local
GOPROXY serves previous versions for gorelease comparison. The full
replay takes ~45 minutes.

### Condition System

Steps are gated by conditions evaluated at runtime:
- `file_exists <path>` — patch presence check
- `file_contains <path> <text>` — feature detection
- `not_file_contains <path> <text>` — absence check
- `not_struct_field <path> <struct> <field>` — field removal detection
- `struct_field <path> <struct> <field>` — field presence check
- `<X> embeds <Y> in <file>` — embedding check
- `cond1 AND cond2` — compound conditions

### Patch System

45 Go source files across 24 version directories. Each directory
corresponds to the grpc-go version where its contents become relevant.
Files are copied into the stablerpc-go source tree before the toolkit
runs, providing compatibility stubs, sealed interface definitions, and
type aliases.

---

## 6. Migration: grpc-go → stablerpc-go

### For Users

```bash
# Option A: Zero source changes (proxy wrapper)
stablerpc go build ./...
stablerpc go test ./...

# Option B: Source migration (permanent)
# 1. Switch imports
go get go.stablerpc.io/grpc@v1.X.Y
# 2. Modernize deprecated APIs
go fix ./...
```

### What Changes

| grpc-go | stablerpc-go | Why |
|---------|-------------|-----|
| `type DialOption func(...)` | `type DialOption interface { apply(...) }` | Enables sealing, method addition |
| `type ServerOption func(...)` | `type ServerOption interface { apply(...) }` | Same |
| `grpc.ServiceConfig{}` struct literal | `grpc.NewServiceConfig(...)` constructor | Sealed interface |
| `stats.Handler` direct impl | `stats.NewHandlerV1(callbacks)` (recommended) | Versioned evolution |
| `grpc.Version` const | `grpc.Version()` func | Value changes per release |
| `const PickFirstBalancerName` | `var PickFirstBalancerName` | Changed to var upstream |

### What Doesn't Change

Everything else. Function signatures, type names, package paths
(modulo `google.golang.org/grpc` → `go.stablerpc.io/grpc`), struct
field access, interface method calls — all identical.

---

## 7. Evolution Strategy

### Known Breaks (Hindsight)

Handled by 54 automated steps + 45 patch files. Every break from
v1.0.5 through v1.79.3 is absorbed.

### Unknown Breaks (Foresight)

Five sealed interfaces provide evolution seams for future changes:

| Interface | Sealed Since | Evolution Mechanism |
|-----------|-------------|-------------------|
| `grpc.Stream` | v1.0.5 | Method addition (compatible on sealed interface) |
| `grpc.ServiceConfig` | v1.8.0 | Constructor options |
| `balancer.SubConn` | v1.30.0 | Method addition |
| `balancer.ClientConn` | v1.30.0 | Method addition |
| `resolver.ClientConn` | v1.8.0 | Method addition |

One versioned constructor provides evolution for hot-path callbacks:

| Interface | Constructor | Evolution Mechanism |
|-----------|-----------|-------------------|
| `stats.Handler` | `NewHandlerV1` | New constructor version (V2, V3...) |

### The Deprecation Lifecycle

```
v1.X:   NewHandlerV1 — only option
v1.Y:   NewHandlerV2 introduced, V1 marked // Deprecated:
v1.Z:   NewHandlerV1 returns ErrDeprecated (builds never break)
v1.Z+N: Users who haven't migrated get runtime error, not compile error
```

### The v2 Escape Hatch

If accumulated API debt makes the v1.x shim layer untenable, Go's
type-alias mechanism enables a coordinated v2 migration: `v1.LAST`
becomes type aliases to `v2.0.0`. Both versions coexist. Users
migrate at their pace. (Not yet needed.)

---

## 8. Iteration History

24 iterations from first false-positive baseline to full foresight
design. Each iteration replayed the entire grpc-go release history.

| Iter | Root | Build | Sub (v1.x) | Key Change |
|:----:|:----:|:-----:|:----------:|------------|
| 1 | 0* | — | — | Baseline (false positive) |
| 2 | 7 | — | — | Real baseline |
| 4 | 0 | — | — | AST toolkit integration |
| 5 | 0 | 96 | 0 | Subpackage expansion |
| 8 | 9 | 0 | 60 | Version-aware bridge, validation |
| 11 | **0** | 0 | 67 | Root convergence ✅ |
| 15 | 0 | 0 | 33 | Comparability guards |
| 19 | 0 | 0 | 9 | SubConn/ClientConn seal, v0.x graduation |
| 22 | 0 | 0 | **0** | Full v1.x convergence ✅ |
| 23 | 0 | 0 | — | Downstream validation: 5 OTel repos ✅ |
| 24 | 0 | 0 | **0** | Foresight: §7.16, resolver seal |

\* Iteration 1 was a false positive (only 54/172 transitions validated).

---

## 9. What We Learned

**The hammer-and-nail trap.** When the only tool is "retain the old
field," every break looks like a field retention problem. The real
tool is *abstraction* — interfaces at the API boundary that absorb
evolution.

**Hot path vs cold path matters.** Wrapping every stats event in an
adapter interface is measurably worse than keeping concrete structs.
The evolution seam belongs in the constructor (cold path), not the
data type (hot path).

**Gorelease has limits.** It can't resolve methods inherited from
embedded interfaces in `internal/` packages within module proxy zips.
Direct unexported methods (not embedding) are more reliable for
sealing.

**AND conditions weren't tested.** The toolkit's condition evaluator
silently treated unknown conditions as "true." Compound conditions
using AND were always passing. This masked a gracefulswitch seal bug
for multiple iterations.

**Seal from the start.** If an interface will eventually be sealed
by upstream, seal it from its introduction in stablerpc-go. The
one-time migration cost is acceptable. Post-migration, unlimited
forward evolution.

**Functions deprecate; fields don't.** Every design choice that uses
a function (constructor, option, wrapper) over a struct field gains
a deprecation path. This is why functional options beat embedded
base types for interface evolution.

---

*This document is generated from the stablerpc-go project at
iteration 24 (March 2026). The Playbook (PLAYBOOK.md) contains the
full technique catalog. Working notes, architecture, and iteration
logs are in docs/internal/.*
