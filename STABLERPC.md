# stablerpc-go

*A serious joke about Go API compatibility.*

---

## 1. What Is This?

`stablerpc-go` is a fork of [`google.golang.org/grpc`](https://github.com/grpc/grpc-go)
that reorganizes the codebase into a multi-module structure with honest
semver stability guarantees. It changes nothing conceptually — it is the
same gRPC implementation, the same wire protocol, the same features. The
only difference is that it tells the truth about what is stable and what
is not, using Go's own module system as the mechanism.

The name is the joke. The engineering is real.

## 2. The Problem

grpc-go ships all of its code — stable core, experimental extensions,
internal utilities, test infrastructure, generated protos — in a single
`google.golang.org/grpc` module at v1.x. Every release is v1.x, so
Go's module system treats every release as a stability commitment. But
`gorelease` flags **every single release** (174/174 transitions
analyzed) as containing incompatible changes. 60% of those are
false positives caused solely by the `Version` constant changing
value — a `gorelease` artifact that is trivially fixable (see §4).
Even after filtering that noise, **43% of releases contain real,
substantive API-breaking changes** (see [docs/evidence/ANALYSIS.md](./docs/evidence/ANALYSIS.md)
for the exhaustive `gorelease` analysis).

The "EXPERIMENTAL" label in godoc comments is invisible to Go tooling.
`go get -u` will happily upgrade you to a version that removes the API
you depend on, because the module version says it's compatible.

The damage is broader and more insidious than a project simply breaking
its own users. Consider OpenTelemetry as a case study:

The OTel SDK and Collector act as **frameworks** for setting up RPC
services. They use a relatively small, conservative slice of the
grpc-go API surface — `Dial`/`NewClient`, `NewServer`, credentials,
metadata, status codes — precisely the packages we classify as Tier 1
stable core above. When grpc-go cuts a new release, OTel's own code
almost always compiles fine, because OTel happens to live within the
stable subset of a module that *claims* to be entirely stable.

This creates a false sense of safety. OTel's CI stays green. The
upgrade looks clean. And because **security policy demands it** — any
responsible project must update to the newest release of its
dependencies as quickly as possible to avoid exposure to
vulnerabilities — OTel eagerly takes these updates. The Collector's
"builder" tool regenerates `go.mod` from scratch by default, pulling
the latest compatible version of every dependency. Since grpc-go is
v1.x, every release is "compatible." So the update happens
automatically, silently, and immediately.

**Here is where the pain multiplies.** OTel's users, partners, and
downstream developers don't just use OpenTelemetry — they also depend
on grpc-go directly. And unlike OTel, which touches only the stable
core, these users are far more likely to depend on the experimental
corners of the API: custom resolvers, custom balancers, stats handlers,
channelz, the very packages that grpc-go routinely breaks. When OTel
bumps its grpc-go floor, it forces that bump on every downstream
consumer. A user who was happily pinned at grpc-go v1.65.0 — because
their custom balancer works there — is now forced to v1.66.0 or later
by an OTel update, and their code breaks.

**OTel becomes the transmission vector for grpc-go's instability.**
Not because OTel is careless, but because it is *responsible* — it
follows security best practices and updates its dependencies. The
monolithic v1.x module turns OTel's diligence into collateral damage
for the ecosystem. etcd, Kubernetes, Teleport, google-cloud-go, and
countless smaller projects have all experienced this same dynamic.

## 3. The Solution

Split grpc-go into multiple Go modules with version numbers that
reflect actual stability:

- **`go.stablerpc.io/grpc` (v1.x)** — The stable core that the vast
  majority of users depend on. This module's API surface will pass
  `gorelease` checks across every minor release. Period.

- **`go.stablerpc.io/grpc/resolver` (v0.x)** — The resolver extension
  point. API may change between minors.

- **`go.stablerpc.io/grpc/balancer` (v0.x)** — The balancer extension
  point. API may change between minors.

- **`go.stablerpc.io/grpc/stats` (v0.x)** — The stats handler API.

- **Additional v0.x modules** for other experimental subsystems
  (xds, orca, channelz, etc.)

Users who only import the stable core get real semver guarantees.
Users who import experimental modules get honest v0.x signaling and
can pin versions knowingly.

### 3.1 The Migration Promise

Moving from `google.golang.org/grpc` to `go.stablerpc.io/grpc` requires
**one last breaking change**: rewriting import paths. After that, a
user gets a guarantee that holds across all of time.

Concretely:

- **Every stablerpc-go release carries migration notes** for users
  arriving from the corresponding grpc-go version. A user at
  grpc-go v1.55.0 reads the stablerpc-go v1.55.0 migration notes,
  rewrites their imports, and is done. They are now on stable ground.

- **A user may choose to stay at a fixed version.** A project that
  migrates to stablerpc-go v1.30.0 and never updates should continue
  to work as a dependency of any newer project — including one that
  uses stablerpc-go v1.79.0. This is what v1.x means in Go modules:
  v1.30.0 and v1.79.0 coexist. The older version may be less
  efficient at runtime (it lacks optimizations added in later
  releases), but it compiles, links, and functions correctly. Users
  update on their own timeline, not because a dependency forced them.

- **Conversely, a user at stablerpc-go HEAD can depend on any library
  that uses any older stablerpc-go version.** The v1.x contract flows
  in both directions. If library A uses stablerpc-go v1.10.0 and
  application B uses stablerpc-go v1.70.0, Go's MVS selects v1.70.0
  and everything works — because v1.70.0 is backward-compatible with
  v1.10.0. This is the promise grpc-go makes but does not keep.
  stablerpc-go keeps it.

- **Runtime cost is acceptable.** Some stability techniques (wrapper
  functions, deprecated methods that delegate to new ones, pointer
  allocations for compatibility shims) add a small runtime cost. This
  is the price of stability. A user who cares about that cost can
  update to the latest API at their own pace. A user who cares about
  not breaking can stay where they are. Both are valid choices, and
  the module system supports both — *if the version numbers are
  honest.*

This is not a novel idea. It is what every Go v1.x module promises.
stablerpc-go simply delivers on the promise.

## 4. The Stable Core — What Goes in v1.x?

Based on analysis of four OpenTelemetry repositories (collector,
collector-contrib, opentelemetry-go, opentelemetry-go-contrib), the
following packages constitute the "minimal user" API surface — the
packages that the vast majority of gRPC users actually import:

### Tier 1: Overwhelmingly used (stable core, v1.x)

| Package | Import Count (4 repos) | Description |
|---------|----------------------|-------------|
| `grpc` (root) | 129 | `Dial`, `NewClient`, `NewServer`, `ServerOption`, `DialOption`, etc. |
| `grpc/codes` | 82 | Status codes |
| `grpc/status` | 82 | Error status handling |
| `grpc/credentials` | 41 | TLS credentials, `TransportCredentials` |
| `grpc/credentials/insecure` | 40 | `NewCredentials()` |
| `grpc/metadata` | 45 | Request/response metadata |
| `grpc/encoding` | 5 | Codec registration |
| `grpc/encoding/gzip` | 12 | Gzip compressor |
| `grpc/grpclog` | 4 | Logging interface |
| `grpc/keepalive` | 1 | Keepalive parameters (pure data types) |
| `grpc/backoff` | 6 | Backoff configuration (pure data types) |
| `grpc/connectivity` | 1 | Connection state constants |
| `grpc/peer` | 5 | Peer information |

### Tier 2: Important but historically unstable (v0.x modules)

| Package | Import Count | Why v0.x |
|---------|-------------|----------|
| `grpc/resolver` | 4 | 9+ years "experimental", 38+ interface breaks |
| `grpc/balancer` | 1 | 9+ years "experimental", major API rewrites |
| `grpc/stats` | 11 | `InPayload.Data` removed in v1.66.0; interface changes |
| `grpc/health` | 1 | Coupled to generated proto changes |
| `grpc/health/grpc_health_v1` | 4 | Generated proto code |
| `grpc/reflection` | 1 | Server reflection |
| `grpc/mem` | 1 | Memory management (new, unstable) |

### Tier 3: Test/internal/niche (v0.x or excluded)

| Package | Notes |
|---------|-------|
| `grpc/test/bufconn` | Test infrastructure |
| `grpc/interop/grpc_testing` | Interop test protos |
| `grpc/experimental` | Explicitly experimental |
| `grpc/xds` | xDS support (large, complex, evolving) |
| `grpc/orca` | Load reporting |
| `grpc/channelz` | Debug introspection |
| `grpc/benchmark` | Benchmarks |

### Design Decisions

The open questions from earlier drafts have been resolved into firm
design principles. These are not tentative — they define the project.

#### 1. The `grpc` root package must be split

The root package is the most imported package in grpc-go. It contains
`DialOption`, `ServerOption`, `CallOption` types, functional option
constructors (`WithTransportCredentials`, `WithBlock`, etc.), and the
core `Dial`/`NewClient`/`NewServer` entry points. Some of those
option constructors reference types from experimental subsystems.

**Decision:** The stable root module (`go.stablerpc.io/grpc` v1.x)
contains *only* the stable subset of the root package. Every type,
function, or option constructor that references an experimental type
or that has historically been subject to breakage is relocated to the
appropriate v0.x module. Experimental option constructors that return
`grpc.DialOption` or `grpc.ServerOption` live in their v0.x modules
and use adapter functions to produce the opaque option type. The root
package is untangled — surgically, release by release.

#### 2–3. Evolving interfaces (`encoding`, `credentials`, `stats`)

The `Codec` interface in `encoding`, the `TransportCredentials`
interface in `credentials`, and the `stats.Handler` interface have
all changed over grpc-go's history. Rather than declaring any of
them "stable enough" based on a snapshot, we establish a **repeatable
stabilization process** (see §6) that replays *every grpc-go release
from v1.0.0 forward* and applies the correct interface evolution
technique at the moment each change occurs.

We draw from three proven approaches in the Go ecosystem:

- **OTel Collector sealed interface pattern:** Interfaces are sealed
  via an unexported method. For every method in the interface, a
  corresponding `type <Method>Func func(…)` declaration exists in the
  same package. The function type implements the interface method on
  itself, with nil-as-no-op semantics. New capabilities are added
  through functional options on the sealed constructor. External code
  cannot implement the interface directly but can embed the function
  types to get automatic no-op behavior. See the [Component Interface
  Guidelines RFC](https://github.com/open-telemetry/opentelemetry-collector/pull/14532)
  for the full specification.

- **OTel Collector open interface pattern:** Open interfaces are
  implemented by extensions and discovered through type assertions at
  runtime. They **MUST remain unchanged** — evolution is via companion
  interfaces, never by adding methods. Consumers check capabilities
  using Go's type assertion syntax. Multiple independent
  implementations can exist. This preserves the ability to create new
  extension points without breaking existing implementations.

- **OTel SDK pattern (embedded no-op base):** Interfaces embed a sealed
  base type that contains no-op implementations of all future methods.
  When a new method is added to the interface, the base type already
  satisfies it, so existing implementers do not break. Implementers
  override the no-op when they are ready.

The right technique depends on a fundamental classification of each
interface: **sealed** or **open**.

- **Sealed interfaces** are provided by a package and consumed by
  users. External implementations are prevented. They evolve by
  adding methods + functional options to the constructor.

- **Open interfaces** are implemented by external code and discovered
  via type assertions. They evolve only by creating companion
  interfaces. Open interfaces MUST NOT gain new methods under v1.x.

This classification directly determines the evolution strategy for
every interface in stablerpc-go's stable core:

| Interface | Classification | Rationale |
|-----------|---------------|-----------|
| `ServerStream` | **Open** → convert to **Sealed** | Widely wrapped by interceptors via embedding. Sealing + providing `WrapServerStream(base, opts...)` constructor preserves embedding while enabling safe method addition. |
| `ClientStream` | **Open** → convert to **Sealed** | Same reasoning as ServerStream. |
| `Stream` | **Open** → convert to **Sealed** | Embedded in ServerStream/ClientStream. |
| `DialOption` | **Sealed** | Users consume, never implement. Already func-based at v1.0.0, later becomes interface. |
| `ServerOption` | **Sealed** | Same as DialOption. |
| `CallOption` | **Sealed** | Same as DialOption. |
| `ServiceRegistrar` | **Sealed** | Only `*Server` implements it. |
| `credentials.TransportCredentials` | **Open** | Users implement custom credentials (TLS, ALTS, insecure). |
| `encoding.Codec` | **Open** | Users implement custom codecs. |
| `stats.Handler` | **Open** | Users implement stats handlers (OTel, Prometheus). |

For the three stream interfaces (ServerStream, ClientStream, Stream),
the sealed conversion provides a **functional wrapper constructor**:

```go
// WrapServerStream returns a ServerStream that delegates to base,
// with overrides applied via options.
func WrapServerStream(base ServerStream, opts ...ServerStreamOption) ServerStream

// Option types for method overrides:
type ServerStreamOption func(*serverStreamWrapper)
func WithServerStreamContext(ctx context.Context) ServerStreamOption
func WithServerStreamSetHeader(fn func(metadata.MD) error) ServerStreamOption
```

This replaces the current ecosystem practice of embedding
`grpc.ServerStream` in a struct and overriding methods manually.
Existing embedding code still compiles (the sealed interface accepts
embedding through the unexported method), but the constructor path is
preferred and documented. The constructor path is what makes future
method additions safe: when a new method is added to ServerStream,
`WrapServerStream` handles it automatically.

**Design principle:** Public interface method signatures should
reference other interfaces, not concrete types, wherever possible.
This enables the method's contract to evolve without changing the
signature. When a method must reference a concrete type (e.g.,
`metadata.MD`), that type must itself be stable and well-understood.

These patterns, together with the Go team's compatibility guidelines,
form the basis of the **Stability Playbook** (see §7). The playbook
is the authoritative reference for every stabilization decision.

#### 4. The `Version` constant

grpc-go exports `const Version = "1.X.Y"`. Every release changes this
value, and `gorelease` flags it as an incompatible change because
`gorelease` treats any change to an exported constant's value as a
breaking API change — the constant could appear in compiled code as
an inlined literal, so changing its value changes the behavior of
already-compiled binaries. This is technically correct: Go inlines
constant values at compile time, so a program compiled against
`const Version = "1.65.0"` will continue to report "1.65.0" even
after upgrading the module, unless recompiled. The constant's value
is part of the API contract.

**Decision:** Replace the constant with a function:
`func Version() string { return "1.X.Y" }`. Function return values
are not inlined at compile time, are not part of the API surface that
`gorelease` checks, and always reflect the linked module's actual
version at runtime. This is the cleanest fix: it preserves the public
API (callers change `grpc.Version` to `stablerpc.Version()`), eliminates
the `gorelease` noise permanently, and is semantically correct — a
version should be queried, not compiled in.

#### 5. The protoc plugin

grpc-go's code generator, `protoc-gen-go-grpc`, emits Go source files
that hard-code `import "google.golang.org/grpc"` (and sub-packages like
`codes`, `status`, `metadata`). stablerpc-go uses different import
paths (`go.stablerpc.io/grpc`), so the upstream plugin generates code that
won't compile against stablerpc-go modules.

This is the same migration cost that Connect imposes:
`protoc-gen-connect-go` generates code importing `connectrpc.com/connect`
instead of `google.golang.org/grpc`. Any project that changes grpc-go's
module path — whether by rewriting the API (Connect) or repackaging it
(stablerpc-go) — inherits this problem.

**Decision:** stablerpc-go ships a forked protoc plugin,
`protoc-gen-stablerpc-go`, that generates identical service stubs but
with `go.stablerpc.io/grpc` import paths. The plugin is maintained as a
separate module (`go.stablerpc.io/grpc/cmd/protoc-gen-stablerpc-go`, v0.x)
and is included in the release verification pipeline (see §8).

This brings `google.golang.org/protobuf` — the protobuf runtime that
both plugins depend on — into the project's dependency and compatibility
surface. Changes in the protobuf runtime or in `protoc-gen-go-grpc`'s
code generation templates may require corresponding updates to
`protoc-gen-stablerpc-go`. If those changes are incompatible with the
stable core's v1.x contract — for example, if a new protobuf major
version alters the generated service registration API in ways that
cannot be absorbed by the playbook techniques — **that is an acceptable
reason for a v2.x release of `go.stablerpc.io/grpc`.** Google/Go protobuf
ecosystem changes are outside our control and outside the scope of
the stability pledge; a v2.x forced by protobuf is honest semver
working exactly as intended.

#### 6. Protobuf scope and non-goals

stablerpc-go's stability pledge covers the **gRPC Go API** — the
module boundary that downstream users import. It does **not** attempt
to stabilize the protobuf ecosystem itself. Concretely:

- **We accept protobuf breakage as necessary.** The Go protobuf team
  (`google.golang.org/protobuf`) executed a well-planned migration from
  the legacy `github.com/golang/protobuf` API. That migration was
  disruptive but honest: it followed semver (v2 module path) and was
  broadly well-received. We do not second-guess it or try to paper over
  it.

- **We accept gogo-protobuf deprecation.** The OTel Collector's `pdata`
  modules historically used `github.com/gogo/protobuf` (gogoprotobuf)
  for performance-critical marshaling. Gogo has been deprecated for
  years and is now being replaced by either `google.golang.org/protobuf`
  directly or by OTel's own custom serialization. Any breakage caused by
  the gogo→google protobuf migration in OTel is OTel-internal and
  **outside our scope**. Our validation suite should not fail due to
  pdata/gogo changes — if it does, we document the failure as
  OTel-internal breakage (see §8, OTel-Internal Breakage).

- **`go.opentelemetry.io/proto/otlp` must be factored into validation.**
  The OTel Collector and SDK depend on
  [`opentelemetry-proto-go`](https://github.com/open-telemetry/opentelemetry-proto-go),
  which provides generated OTLP protobuf bindings. These bindings import
  `google.golang.org/grpc` for the gRPC service stubs (e.g.,
  `TraceServiceClient`, `MetricsServiceClient`). In our validation
  suite, the proto-go module must likewise be `replace`-directed to use
  stablerpc-go, or its generated `_grpc.pb.go` stubs must be
  regenerated with `protoc-gen-stablerpc-go`. The Collector's own
  `pdata/internal/otelgrpc` package already hand-writes gRPC service
  wrappers (rather than using generated stubs), so pdata itself needs
  only a `replace` directive, not regeneration.

- **Validation must include protoc toolchain setup.** When running the
  OTel Collector retrospective (§8), the validation script
  (`stablerpc-validate`) must:
  1. Install `protoc` (the protobuf compiler) at the version used by
     the OTel release under test.
  2. Install `protoc-gen-stablerpc-go` (our forked codegen plugin) or,
     during early passes, simply apply `replace` directives to redirect
     `google.golang.org/grpc` → `go.stablerpc.io/grpc` in the proto-go
     module's go.mod.
  3. Verify that the OTLP gRPC service stubs compile against
     stablerpc-go's stable API surface.

  The `replace`-directive approach is strongly preferred during the
  initial passes: it avoids regenerating proto stubs entirely and
  instead proves that the *existing* generated code — which uses
  `google.golang.org/grpc` types like `grpc.ClientConn`, `codes.Code`,
  `status.Error`, `metadata.MD` — is type-compatible with
  stablerpc-go's re-exported equivalents. Since stablerpc-go IS
  grpc-go (same code, rewritten imports), this should hold by
  construction. The `replace` directive makes Go's type system
  verify it.

## 5. Module Dependency Graph

```
go.stablerpc.io/grpc (v1.x)             ← stable core
  ├── go.stablerpc.io/grpc/codes        ← sub-package of core module
  ├── go.stablerpc.io/grpc/status
  ├── go.stablerpc.io/grpc/metadata
  ├── go.stablerpc.io/grpc/credentials
  ├── go.stablerpc.io/grpc/encoding
  ├── go.stablerpc.io/grpc/keepalive
  ├── go.stablerpc.io/grpc/backoff
  ├── go.stablerpc.io/grpc/connectivity
  ├── go.stablerpc.io/grpc/peer
  └── go.stablerpc.io/grpc/grpclog

go.stablerpc.io/grpc/resolver (v0.x)    ← experimental, depends on core
go.stablerpc.io/grpc/balancer (v0.x)    ← experimental, depends on core + resolver
go.stablerpc.io/grpc/stats (v0.x)       ← experimental, depends on core + metadata
go.stablerpc.io/grpc/health (v0.x)      ← depends on core + generated protos
go.stablerpc.io/grpc/xds (v0.x)         ← depends on resolver + balancer + ...
go.stablerpc.io/grpc/test (v0.x)        ← test utilities
go.stablerpc.io/grpc/interop (v0.x)     ← interop testing
```

All Tier 1 packages live as sub-packages within a single v1.x module.
If the stabilization process discovers that a Tier 1 package is
empirically unstable during replay, it is extracted to its own v0.x
module at the point in history where instability is first observed.

## 6. The Stabilization Process

### Philosophy

This is not a one-shot fork. It is an **iterative, repeatable process**
that replays the entire grpc-go release history and produces a stable
module at each step. The process is designed to be executed by an
agent with an oracle (human operator) in the loop, refined across
multiple passes, and ultimately encoded into scripts that produce
deterministic, identical outcomes.

### Starting Point

- **grpc-go base version:** v1.0.0
- **stablerpc-go initial release:** v1.0.0
- **Replay window:** v1.0.0 → HEAD (every minor and patch release)

We go all the way back to v1.0.0 for two reasons:

1. **Completeness.** The goal is to demonstrate that a stable v1.x
   module *could have existed* for the entire lifetime of grpc-go.
   Starting at v1.49.0 would leave the first 48 releases unexamined
   and miss early design decisions that compound into later breakage.

2. **Forward planning.** By seeing the full arc of API evolution, we
   can make stabilization decisions at v1.5.0 that prevent breakage
   at v1.66.0. The iterative process makes this possible: the first
   pass learns where the pain is; subsequent passes apply that
   knowledge retroactively.

**Note on pre-module versions:** grpc-go did not have `go.mod` files
until approximately v1.15.x. For earlier versions, we retroactively
synthesize `go.mod` files. This is justified: the Go team itself
promised compatibility before introducing the module system, and
semver breakage is semver breakage regardless of whether `go.mod`
exists to enforce it. We ground ourselves in the *concept* of
breaking changes and semver, not the mechanical presence of a
`go.mod` file.

### The Iterative Pass Model

The stabilization process is designed to run in **multiple passes**
over the same release history. Each pass produces better decisions
than the last.

#### Pass N (any pass)

For each grpc-go version transition (e.g., v1.X.0 → v1.(X+1).0):

1. **Change Summary.** The agent examines the diff between grpc-go
   releases and produces a structured summary of all API changes:
   additions, removals, modifications, interface method changes,
   type changes, constant/variable changes.

2. **Consult the Playbook.** The agent applies the Stability Playbook
   (§7) to classify each change and determine the correct technique
   for absorbing it without breaking the v1.x module (or, for v0.x
   modules, whether a minor bump suffices).

3. **Consult Previous-Pass Output (if available).** If this is pass
   N > 1, the agent presents the summary of what the operator/agent
   decided in pass N-1 for this same release. This gives the current
   oracle the opportunity to critique previous decisions with the
   benefit of hindsight (e.g., "in pass 1 we added method X to the
   stable interface, but we now know it changes again in v1.66.0 —
   use the sealed-interface pattern instead").

4. **Oracle Decision.** For any change that the playbook cannot
   resolve mechanically — novel situations, judgment calls about
   what is "stable enough," cases where two valid techniques apply —
   the oracle makes the call. The decision is recorded as a
   structured artifact.

5. **Apply.** The agent applies the grpc-go changes to the
   stablerpc-go tree, using import path rewriting and the decided
   stabilization technique.

6. **Verify.** Run `gorelease` against the previous stablerpc-go
   release for the v1.x module. **It must pass clean.** Run
   `go build ./...` and `go vet ./...` on all modules. Verify that
   `protoc-gen-stablerpc-go` generates code that compiles against
   the current stablerpc-go modules — regenerate the test service
   stubs and build them.

7. **Record.** Produce a per-version artifact containing:
   - The change summary
   - The playbook rules applied
   - The oracle's decisions (if any)
   - The previous-pass decisions (if any) and whether they were
     upheld or revised
   - The `gorelease` output
   - The stablerpc-go version tag
   - **Migration notes** for users arriving from this grpc-go version:
     which symbols were renamed, which wrappers were introduced, which
     v0.x modules must be imported separately. A user reading these
     notes should be able to rewrite `google.golang.org/grpc` →
     `go.stablerpc.io/grpc` in their go.mod and resolve every resulting
     compilation error by following the notes.

#### First Pass (No Prior Output)

The first pass has no previous decisions to consult. The oracle makes
fresh decisions at every point of ambiguity. The output of the first
pass serves as the baseline for all subsequent passes. Expect this
pass to produce some suboptimal decisions — that is by design. The
iterative model exists precisely because perfect foresight is
impossible.

#### Subsequent Passes (Refinement)

Each subsequent pass has access to every previous pass's decisions
and their downstream consequences. The oracle can see: "at v1.20.0 we
chose technique A for interface X; this forced a major version bump
at v1.45.0 because technique A couldn't absorb a later change. In
this pass, use technique B at v1.20.0 instead."

The goal is convergence: after enough passes, the decisions stabilize
and the process produces the same output regardless of oracle input.
At that point, the process is fully automated.

#### Encoding the Stabilized Process

Once a pass produces clean `gorelease` output across all versions
with no oracle overrides, the per-version artifacts are compiled into
a **stabilization routine**: a deterministic script that, given the
grpc-go source at version N and the stablerpc-go state at version
N-1, produces the stablerpc-go state at version N with zero human
input.

This routine contains, for each version:
- The analysis of what changed
- The history of oracle decisions across passes
- The final stabilization technique applied
- The expected `gorelease` output

For **new grpc-go releases** (beyond the replayed history), there is
no stabilization routine. The agent prepares the change summary,
consults the playbook, and presents the situation to the oracle. The
oracle's decisions for new versions become the seed for the next
iterative pass once enough new versions accumulate to warrant one.

## 7. The Stability Playbook

A separate document — the **Stability Playbook** — serves as the
authoritative cheat sheet for every stabilization decision. It is a
living document, refined across passes. It draws from three sources:

### Sources

1. **The Go Blog compatibility guidelines.** The Go team's published
   guidance on module versioning, interface evolution, and the meaning
   of semver in Go. The blog post is thorough on specific topics:
   functions and their signatures, struct fields (exported vs. not),
   the options-via-functions and options-via-config-struct patterns,
   comparability semantics and how the language enforces them, and the
   implications of adding methods to interfaces. It is the closest
   thing Go has to a **building code** for API stability — a set of
   rules that, if followed, produce software that won't break its
   users.

   But a building code is not a construction manual. No one builds a
   building by reading the building code; the code tells you what the
   finished structure must withstand, not how to frame the walls or
   pour the foundation. Similarly, `gorelease` is the **building
   inspector** — it examines the finished artifact and tells you
   whether it passes code. It is a tool of *enforcement*, not of
   *construction*. What the Go ecosystem is missing, and what this
   playbook aims to be, is the **construction process**: how you
   actually build a module that meets the code and passes inspection
   at every release, especially when absorbing changes from an
   upstream dependency that doesn't follow the code itself.

   We treat the Go blog guidelines as the foundation — they define
   the rules we must satisfy. But the playbook goes further: it
   prescribes the specific techniques, patterns, and decision
   procedures for *constructing* a stable API in the face of
   upstream instability.

2. **The OTel Collector contributor guidelines.** The Collector
   project has developed a mature approach to API stability using
   sealed interfaces with functional options. Interfaces are sealed
   via an unexported method; new capabilities are introduced through
   companion interfaces or option types. This is documented in the
   Collector's style guide and contributor docs.

3. **The OTel SDK contributor guidelines.** The SDK uses a
   "voluntary embedded-unbreakable" pattern: interfaces embed a
   sealed base type containing no-op implementations of future
   methods. This is documented in the SDK's compatibility
   guidelines.

### Playbook Structure

The playbook is organized by **change type**, not by package. For
each type of change, it prescribes the technique to use:

| Change Type | Technique | Source |
|-------------|-----------|--------|
| New method added to interface | Companion interface or embedded no-op base | Collector / SDK |
| Method removed from interface | Retain as no-op on base; deprecate | SDK |
| Method signature changed | New companion interface with new signature; old method delegates | Collector |
| Struct field added | Always use functional options, not raw structs | Go blog |
| Struct field removed | Deprecate, retain as no-op | General |
| Struct field type changed | New field with new type; old field wraps | General |
| Function added | Non-breaking; just add it | — |
| Function removed | Deprecate in prior release; retain as wrapper | General |
| Function signature changed | New function with new signature; old function wraps | General |
| Constant value changed | Convert to `func` returning the value (see §4, decision 4) | stablerpc |
| Type alias introduced | Non-breaking | Go spec |
| Package removed | Move to v0.x module before removal | By design |
| Package moved | Type aliases in old location forwarding to new | Go blog |
| Behavior change (same API) | Not detectable by gorelease; document and test | — |

The playbook also contains a **decision tree** for the oracle:

1. Is the change in a v0.x module? → Take it as-is. Bump minor.
2. Is the change in the v1.x module? →
   a. Can it be absorbed with a companion interface? → Do so.
   b. Can it be absorbed with an embedded no-op base? → Do so.
   c. Can it be absorbed with a type alias or wrapper? → Do so.
   d. Can it be absorbed with deprecation + new API? → Do so.
   e. Is it a genuine, irreconcilable API break? → **Major version
      bump.** Document why no technique suffices.

The playbook is developed and refined across stabilization passes.
New entries are added whenever the oracle encounters a situation the
playbook doesn't cover.

## 8. The Validation Test Suite

### Purpose

The test suite proves that stablerpc-go's stability pledge holds in
practice: the OpenTelemetry ecosystem — four repositories spanning
Collector and SDK, core and contrib — builds successfully against
stablerpc-go at every point in their shared history with grpc-go.

### Repository Set

| Repository | Role |
|------------|------|
| `opentelemetry-collector` | Collector core |
| `opentelemetry-collector-contrib` | Collector extensions |
| `opentelemetry-go` | Go SDK core |
| `opentelemetry-go-contrib` | Go SDK extensions (stats handler, etc.) |
| `opentelemetry-proto-go` | OTLP protobuf Go bindings (generated gRPC stubs) |

### Mechanism

For each historical pairing of (OTel release, grpc-go version):

1. **Check out** all five OTel repositories at the appropriate tags.
   The OTel repos are codependent — the Collector depends on the SDK,
   contrib repos depend on core repos, and all of them depend on
   proto-go for OTLP bindings. All five must be checked out at
   compatible versions.

2. **Create a `go.work` workspace** tying all five repositories
   together.

3. **Replace dependencies.** This is non-trivial and requires
   investigation. The OTel Collector repos (and possibly the SDK
   repos) maintain an exhaustive set of `replace` directives in
   their `go.mod` files to crosslink internal modules. A `go.work`
   workspace may conflict with these existing `replace` directives,
   or it may be possible to *remove* the crosslink `replace`
   statements entirely and let `go.work` handle inter-module
   resolution. The dependency replacement strategy — whether
   `go.work` alone suffices, whether we must strip existing
   `replace` directives first, or whether we need a hybrid
   approach — is an area for early investigation and will be
   refined during the first validation runs.

4. **Redirect grpc-go → stablerpc-go.** Every OTel module's `go.mod`
   (and proto-go's `go.mod`) must replace `google.golang.org/grpc`
   with `go.stablerpc.io/grpc`. This is the same `replace` technique
   used within stablerpc-go itself. The proto-go module's generated
   `_grpc.pb.go` files import `google.golang.org/grpc` types; the
   `replace` directive ensures they resolve to stablerpc-go's
   equivalent types. No protobuf regeneration is needed for
   validation — the existing stubs use only Tier 1 types
   (`grpc.ClientConn`, `codes.Code`, `status.Error`, `metadata.MD`,
   `grpc.CallOption`, `grpc.ServiceDesc`, etc.) which are
   type-identical in stablerpc-go.

5. **Build**: `go build ./...` across the workspace.

6. **Verify**: zero compilation errors related to grpc-go API surface.
   Failures due to OTel-internal breakage (gogo→google protobuf
   migration, pdata restructuring, etc.) are documented but do not
   count against stablerpc-go's stability record.

### Coverage

The test matrix covers every OTel release from the earliest that
depends on grpc-go through the latest, cross-referenced against the
stablerpc-go version that corresponds to the grpc-go version each
OTel release used. OTel generally takes the latest grpc-go at every
release (or nearly so), which means we validate the full upgrade
path that real users experience.

### OTel-Internal Breakage

The two OTel "sides" (SDK and Collector) are themselves codependent.
OTel-Go has made breaking changes that impact OTel-Collector, though
these were done in 0.x releases where breakage is permitted by semver.
OTel has not intentionally made breaking changes in stable APIs;
however, unintentional breakage may exist. If any OTel-on-OTel
breakage is discovered during validation:

- If it was documented as a bug fix (unintentional, necessary
  breakage), we document it as such in our process artifacts and
  do not count it against stablerpc-go's stability record.
- If it was an undocumented API break, we note it as a finding but
  do not try to fix OTel — our scope is grpc-go stability.

### `gorelease` as the Arbiter

Every stablerpc-go v1.x release must pass `gorelease` with zero
incompatible changes against the previous v1.x release. This is not
aspirational — it is a hard gate. If `gorelease` flags a change,
either the change is moved to a v0.x module, absorbed with a
compatibility technique from the playbook, or — in the worst case —
a major version bump is performed.

The goal, achievable through iterative forward planning, is to
**keep v1.x forever**. If a change in grpc-go truly forces a major
version bump in the stable module, we increment to v2 (or v3, etc.)
and update all four OTel repos in the test suite accordingly. But
each stabilization pass attempts to minimize major version bumps by
applying hindsght: if we know at v1.5.0 that a decision will force
a v2.0.0 at v1.45.0, we make a different decision at v1.5.0.

## 9. Refactoring Tooling

### `cmd/stablerpc-init`
Given a grpc-go tag, produce the initial stablerpc-go tree:
- Create module directories with `go.mod` files (synthesized
  retroactively for pre-module grpc-go versions)
- Move/symlink packages to their new module homes
- Rewrite import paths (`google.golang.org/grpc` → `go.stablerpc.io/grpc`)
- Generate forwarding packages where needed
- Run `go build ./...` and `go test ./...` to verify

### `cmd/stablerpc-advance`
Given the current stablerpc-go state, the next grpc-go tag, and
optionally the previous-pass artifact for this version:
- Diff the grpc-go changes and produce the change summary
- Consult the playbook and apply mechanical transformations
- Present the previous-pass decisions (if any) for oracle review
- Flag any changes requiring oracle input
- Apply decided transformations with import path rewriting
- Run `gorelease` on the v1.x module
- Produce the per-version artifact

### `cmd/stablerpc-check`
Verify the current state:
- Run `gorelease` on all modules
- Run `go build ./...` on all modules
- Run `go vet ./...` on all modules
- Regenerate protoc stubs with `protoc-gen-stablerpc-go` and verify
  they compile against current modules
- Report module version consistency

### `cmd/stablerpc-validate`
Run the OTel validation test suite:
- Check out the four OTel repos at specified tags
- Configure `go.work` and dependency replacement
- Build all repos
- Report pass/fail per OTel version

### `cmd/stablerpc-replay`
Orchestrate a full stabilization pass:
- Iterate from v1.0.0 through HEAD
- Call `stablerpc-advance` at each step
- Collect all per-version artifacts
- Produce a pass-level summary (total oracle decisions, total
  `gorelease` results, major version bumps if any)
- Feed artifacts forward as previous-pass input for the next run

## 10. What Success Looks Like

1. **stablerpc-go v1.x releases spanning the entire grpc-go history**
   (v1.0.0 through HEAD) that all pass `gorelease` with zero
   incompatible changes in the stable module. Ideally, v1.x is
   maintained forever with no major version bump.

2. **All four OTel repositories build** against every corresponding
   stablerpc-go release without modification, across their full
   shared history with grpc-go.

3. **A converged stabilization process** that requires zero oracle
   input for the replayed history and produces deterministic output.

4. **A Stability Playbook** that documents every technique used,
   every decision made, and can be applied mechanically to future
   grpc-go releases.

5. **Per-version artifacts** that record the full history of analysis,
   decisions, and outcomes — serving as both documentation and
   regression tests for the process itself.

6. **A clear, reproducible proposal** that could be adopted by the
   grpc-go maintainers, demonstrating that honest semver is
   achievable for their codebase without sacrificing development
   velocity.

## 11. What This Is NOT

- This is not a competing gRPC implementation. It's the same code.
- This is not a permanent fork. The goal is to demonstrate a path that
  grpc-go could adopt.
- This is not production-ready. Module paths are illustrative. The
  import rewriting is mechanical but incomplete (transitive
  dependencies would also need updating).
- This is not a criticism of grpc-go's correctness or performance.
  The implementation delivers on the gRPC protocol and its feature
  set. The problem is narrowly scoped: the module structure and
  versioning do not reflect the actual stability of the API surface,
  and the ratio of documentation to complexity makes it unnecessarily
  difficult for Go developers to use the library correctly.

## 12. Immediate Next Steps

1. **Draft the Stability Playbook** — synthesize the Go blog
   guidelines, OTel Collector sealed-interface patterns, and OTel
   SDK embedded-base patterns into a single reference document.

2. **Build `stablerpc-init`** — produce the initial stablerpc-go
   v1.0.0 tree from grpc-go v1.0.0, with synthesized `go.mod`.

3. **Run the first stabilization pass** — advance through every
   grpc-go release from v1.0.0 to HEAD, recording oracle decisions
   per-version.

4. **Build the OTel validation suite** — `go.work` + `sed` +
   four OTel repos, verifying builds at every historical pairing.

5. **Run the second pass** — feed first-pass artifacts back in,
   refine decisions with hindsight, and aim for zero major version
   bumps.

6. **Encode the converged process** — compile final artifacts into
   deterministic scripts that reproduce the stable outcome.

## References

### Go Ecosystem

- [Keeping Your Modules Compatible](https://go.dev/blog/module-compatibility) — Go blog post on interface evolution, struct compatibility, and functional options. The foundational source for the Stability Playbook (§7).
  - [Working with Interfaces](https://go.dev/blog/module-compatibility#working-with-interfaces)
  - [Maintaining Struct Compatibility](https://go.dev/blog/module-compatibility#maintaining-struct-compatibility)
- [Minimum Version Selection](https://research.swtch.com/vgo-mvs) — Russ Cox's design doc for MVS, the algorithm that makes Go's dependency resolution deterministic.
- [Semantic Versioning and Human Error](https://sdboyer.io/vgo/failure-modes/) — Sam Boyer's critique of vgo's fail-open semver assumptions.
- [Semantic Versioning 2.0.0](http://semver.org)
- [Detecting Incompatible API Changes](https://github.com/gophercon/2019-talks/blob/master/JonathanAmsterdam-DetectingIncompatibleAPIChanges/slides.pdf) — Jonathan Amsterdam, GopherCon 2019. Motivation and design behind `apidiff` and `gorelease`.

### Tools

- [`gorelease`](https://pkg.go.dev/golang.org/x/exp/cmd/gorelease) — Go API compatibility checker. Used throughout the quantitative analysis in [docs/evidence/ANALYSIS.md](./docs/evidence/ANALYSIS.md).
- [`apidiff`](https://pkg.go.dev/golang.org/x/exp/apidiff) — Underlying API diff engine used by `gorelease`.
- [gorelease issue tracker](https://golang.org/issues/26420) — Upstream tracking issue.
- [Go module tag removal issue](https://github.com/golang/go/issues/34189) — Why published module versions are permanent.

### grpc-go

- [grpc-go repository](https://github.com/grpc/grpc-go)
- [grpc-go releases](https://github.com/grpc/grpc-go/releases)
- [Versioning policy](https://github.com/grpc/grpc-go/blob/master/Documentation/versioning.md)
- [gRPC governance](https://github.com/grpc/grpc-community/blob/master/governance.md)

#### Key grpc-go Issues

| Issue | Topic |
|---|---|
| [#1178](https://github.com/grpc/grpc-go/issues/1178) | Early API stability concern |
| [#1277](https://github.com/grpc/grpc-go/issues/1277) | API breakage discussion |
| [#3669](https://github.com/grpc/grpc-go/issues/3669) | Resolver API break |
| [#3726](https://github.com/grpc/grpc-go/issues/3726) | Balancer API break |
| [#3782](https://github.com/grpc/grpc-go/issues/3782) | Service config break |
| [#3798](https://github.com/grpc/grpc-go/issues/3798) | Metadata API break |
| [#5072](https://github.com/grpc/grpc-go/issues/5072) | Resolver deprecation |
| [#6472](https://github.com/grpc/grpc-go/issues/6472) | Stats handler break |
| [#7049](https://github.com/grpc/grpc-go/issues/7049) | Balancer builder break |
| [#7556](https://github.com/grpc/grpc-go/issues/7556) | Transport credentials break |
| [#7569](https://github.com/grpc/grpc-go/issues/7569) | Interface expansion break |
| [#7592](https://github.com/grpc/grpc-go/issues/7592) | StatsHandler interface expansion |
| [#7679](https://github.com/grpc/grpc-go/issues/7679) | Picker break |
| [#7769](https://github.com/grpc/grpc-go/issues/7769) | Resolver interface expansion |
| [#7794](https://github.com/grpc/grpc-go/issues/7794) | Balancer interface expansion |
| [#7922](https://github.com/grpc/grpc-go/issues/7922) | Load balancer config |
| [#8092](https://github.com/grpc/grpc-go/issues/8092) | Interface growth under v1.x |
| [#8345](https://github.com/grpc/grpc-go/issues/8345) | Recent break report |

### OpenTelemetry

#### Repositories

- [opentelemetry-go](https://github.com/open-telemetry/opentelemetry-go) — Go SDK. Source of the embedded no-op base pattern.
- [opentelemetry-go-contrib](https://github.com/open-telemetry/opentelemetry-go-contrib) — Go SDK extensions and instrumentation.
- [opentelemetry-collector](https://github.com/open-telemetry/opentelemetry-collector) — Collector core. Source of the sealed interface pattern.
- [opentelemetry-collector-contrib](https://github.com/open-telemetry/opentelemetry-collector-contrib) — Collector extensions and components.
- [opentelemetry-go-build-tools](https://github.com/open-telemetry/opentelemetry-go-build-tools) — Crosslink, multimod, and release tooling.

#### Key OTel Documents

- [OTel Go VERSIONING.md](https://github.com/open-telemetry/opentelemetry-go/blob/main/VERSIONING.md) — Versioning policy: v0.x experimental, unified stable version.
- [OTel Go CONTRIBUTING.md](https://github.com/open-telemetry/opentelemetry-go/blob/main/CONTRIBUTING.md) — Functional options, config patterns.
- [OTel Collector VERSIONING.md](https://github.com/open-telemetry/opentelemetry-collector/blob/main/VERSIONING.md) — Component stability levels.
- [OTel Collector component stability](https://github.com/open-telemetry/opentelemetry-collector/blob/main/docs/component-stability.md) — Dev → Alpha → Beta → Stable → Deprecated lifecycle.
- [Component interface RFC PR #14532](https://github.com/open-telemetry/opentelemetry-collector/pull/14532) — Sealed interface design evolution.

#### Key OTel Source Files

- [Collector `component.Component`](https://github.com/open-telemetry/opentelemetry-collector/blob/main/component/component.go) — Sealed interface with unexported method.
- [Collector `extensionmiddleware`](https://github.com/open-telemetry/opentelemetry-collector/blob/main/extension/extensionmiddleware/client.go) — Functional options for middleware evolution.
- [OTel Go SDK `trace/embedded`](https://github.com/open-telemetry/opentelemetry-go/blob/main/trace/embedded/embedded.go) — Embedded no-op base types.
- [OTel Go SDK `trace.Span`](https://github.com/open-telemetry/opentelemetry-go/blob/main/trace/span.go) — Interface with embedded base for forward compatibility.
- [Go `testing.TB`](https://github.com/golang/go/blob/83b181c68bf332ac7948f145f33d128377a09c42/src/testing/testing.go#L564-L567) — Standard library sealed interface precedent.

#### OTel Issues

- [otel-go#5976](https://github.com/open-telemetry/opentelemetry-go/issues/5976) — gRPC proxy OTLP bug caused by grpc-go break.
- [otel-go#7806](https://github.com/open-telemetry/opentelemetry-go/issues/7806) — OTel as grpc-go break transmission vector.

### Downstream Breakage Reports

| Project | Issue | Context |
|---|---|---|
| etcd | [#15145](https://github.com/etcd-io/etcd/issues/15145) | grpc-go break impact |
| etcd | [#19700](https://github.com/etcd-io/etcd/issues/19700) | grpc-go break impact |
| etcd | [PR #21094](https://github.com/etcd-io/etcd/pull/21094) | grpc-go break fix |
| Kubernetes | [#128919](https://github.com/kubernetes/kubernetes/issues/128919) | grpc-go upgrade revert |
| Teleport | [#46006](https://github.com/gravitational/teleport/issues/46006) | grpc-go upgrade revert |
| google-cloud-go | [#11930](https://github.com/googleapis/google-cloud-go/issues/11930) | grpc-go upgrade revert |
| Argo CD | [#20579](https://github.com/argoproj/argo-cd/issues/20579) | grpc-go break impact |
| SpiceDB (authzed) | [#1](https://github.com/authzed/consistent/issues/1) | grpc-go break impact |
| DataDog dd-trace-go | [PR #688](https://github.com/DataDog/dd-trace-go/pull/688), [#120](https://github.com/DataDog/dd-trace-go/issues/120) | grpc-go break impact |
| grpc-gateway | [#358](https://github.com/grpc-ecosystem/grpc-gateway/issues/358) | grpc-go break impact |
| go-grpc-middleware | [PR #38](https://github.com/grpc-ecosystem/go-grpc-middleware/pull/38) | grpc-go break impact |
| Helm | [#2355](https://github.com/helm/helm/issues/2355) | grpc-go break impact |
| Bazel remote-apis-sdks | [#499](https://github.com/bazelbuild/remote-apis-sdks/issues/499) | grpc-go break impact |

### Community Discussion

- [gRPC: The Ugly Parts](https://kmcd.dev/posts/grpc-the-ugly-parts/) — Blog post on grpc-go pain points.
- [HN: Curl 8.0.1 thread](https://news.ycombinator.com/item?id=35244488) — sethammons citing grpc-go as semver anti-example.
- [HN: gRPC Ugly Parts thread](https://news.ycombinator.com/item?id=41431679) — Groxx on grpc-go stability.
- [HN: Connect thread](https://news.ycombinator.com/item?id=31584555) — 308 points. Community reaction to Connect's launch; see [docs/evidence/ANALYSIS.md](./docs/evidence/ANALYSIS.md) Part III for detailed analysis.
- [Connect: A better gRPC](https://buf.build/blog/connect-a-better-grpc) — Buf's Connect framework. Full comparison in [docs/evidence/ANALYSIS.md](./docs/evidence/ANALYSIS.md) Part III.

### Local Analysis Documents

| Document | Purpose |
|---|---|
| [docs/evidence/ANALYSIS.md](docs/evidence/ANALYSIS.md) | Quantitative `gorelease` analysis, OTel vs. grpc-go compatibility approaches, and why Connect isn't the answer |
| [docs/evidence/CASE_STUDIES.md](docs/evidence/CASE_STUDIES.md) | 17 qualitative case studies, severity-scored per-release analysis, and cross-ecosystem resources |

---

*"The best jokes are indistinguishable from good engineering."*
