# The grpc-go Compatibility Problem

*Why stablerpc-go exists: the problem, the data, and why alternatives
don't solve it.*

This document consolidates three perspectives on the grpc-go stability
problem. Part I describes the situation and its impact on the Go
ecosystem (particularly OpenTelemetry). Part II presents the raw
`gorelease` data. Part III explains why ConnectRPC — the most prominent
alternative — doesn't address the problem for deeply integrated
projects.

---

# Part I: The Compatibility Problem and OpenTelemetry's Response


## Executive Summary

The Go ecosystem has a strong social contract around API stability: once
a module reaches v1, its public API must not break without a major
version bump. Go's tooling (`gorelease`, `apidiff`) enforces this
mechanically. The OpenTelemetry project takes this contract seriously —
its Go SDK, Collector, and contrib repositories all have rigorous
versioning and compatibility policies designed to protect downstream
users.

grpc-go, one of the most critical dependencies in the Go ecosystem,
does not honor this contract. An exhaustive `gorelease` analysis of
every consecutive release from v1.15.0 through v1.79.1 shows that
**100% of releases are flagged as incompatible** and **43% contain real,
substantive API breaks** — in minor and even patch releases. This has
caused repeated, documented harm to downstream projects including etcd,
Kubernetes, the OpenTelemetry Collector, and the broader Go community.

This document explains the situation, the evidence, and how OpenTelemetry
is responding with engineering patterns that enable safe interface
evolution — patterns that grpc-go could adopt but has not.

---

## 1. The Go Compatibility Contract

Go's module system embeds semantic versioning into the language toolchain.
The `go` tool resolves dependencies using [Minimum Version Selection
(MVS)](https://research.swtch.com/vgo-mvs), which assumes that v1.x
releases are backward-compatible. When this assumption is violated,
builds across the ecosystem can silently break — there is no mechanism
to express "v1.50 is incompatible with v1.49" in `go.mod`.

The Go project provides `gorelease` and `apidiff` as tools to
mechanically verify API compatibility between releases. These are not
lint suggestions — they detect real compile-breaking changes: removed
symbols, changed function signatures, interface method additions, and
struct comparability losses.

---

## 2. OpenTelemetry's Approach to Stability

### OpenTelemetry Go SDK

The [opentelemetry-go VERSIONING.md](https://github.com/open-telemetry/opentelemetry-go/blob/main/VERSIONING.md)
is a model of careful version management:

- **Experimental modules stay at v0.x**, where semver explicitly permits
  breaking changes. This is honest signaling — consumers know what they
  are opting into.
- **Stable modules share a unified version number** (all stable modules
  release the same version simultaneously), ensuring coherent dependency
  graphs.
- The one documented exception to strict semver — adding methods to
  interfaces — is called out explicitly with a standard warning in
  godoc:
  > Warning: methods may be added to this interface in minor releases.
- The [CONTRIBUTING.md](https://github.com/open-telemetry/opentelemetry-go/blob/main/CONTRIBUTING.md)
  prescribes the functional options pattern, sealed `config` types, and
  the `Option` interface pattern to enable evolution without breakage.

### OpenTelemetry Collector

The [component stability levels](https://github.com/open-telemetry/opentelemetry-collector/blob/main/docs/component-stability.md)
define a graduated maturity model (Development → Alpha → Beta → Stable →
Deprecated) with increasingly strict rules at each level:

- **Alpha**: configuration may change with minimal notice.
- **Beta**: backward-incompatible config changes must include migration
  paths, deprecation warnings, and multi-release transition periods.
- **Stable**: changes must be compatible between minor versions.
  Comprehensive testing, documentation, and observability requirements
  apply.

Crucially, the Collector's Go API guarantees apply to **all signals
simultaneously** once a module reaches v1.x, regardless of individual
signal stability. This prevents the "stable module, experimental
sub-API" loophole that grpc-go exploits.

### The Component Interface Guidelines (PR #14532)

Joshua MacDonald's [RFC for component interface
guidelines](https://github.com/open-telemetry/opentelemetry-collector/pull/14532)
codifies engineering patterns for safe interface evolution in Go — the
exact problem that grpc-go handles destructively. The RFC describes two
categories:

**Sealed interfaces** prevent external implementation (via unexported
`private()` methods) and evolve safely through functional options:

```go
// New capabilities are added via options, not interface changes
func NewFactory(cfgType component.Type, opts ...FactoryOption) Factory
func WithTraces(f CreateTracesFunc, sl StabilityLevel) FactoryOption
// Later: func WithProfiles(f CreateProfilesFunc, sl StabilityLevel) FactoryOption
```

**Open interfaces** invite external implementation and evolve by adding
*new companion interfaces* rather than modifying existing ones:

```go
// Original
type GRPCClient interface {
    GetGRPCClientOptions() ([]grpc.DialOption, error)
}

// Evolution: add a new interface, don't modify the old one
type GRPCClientContext interface {
    GetGRPCClientOptionsContext(context.Context) ([]grpc.ClientOption, error)
}
```

Consumers discover capabilities via type assertions. Old implementations
continue to work. New implementations can opt into new capabilities.
**No existing code breaks.**

Every method in a public interface has a corresponding
`<Method>Func` type (inspired by `http.HandlerFunc`) that provides:
- Nil-safe no-op behavior for unimplemented methods
- Embeddable implementations for test helpers (`NewNop()`, `NewErr()`)
- A path for struct types to inherit interface compliance as interfaces grow

This is the engineering response to grpc-go's approach of simply adding
methods to interfaces and letting downstream implementations fail to
compile.

---

## 3. grpc-go's Versioning Policy: Claims vs. Reality

### What grpc-go claims

From [grpc-go's versioning.md](https://github.com/grpc/grpc-go/blob/master/Documentation/versioning.md):

> The gRPC-Go versioning policy follows the Semantic Versioning 2.0.0
> specification, with the following exceptions:
>
> - MINOR releases will not break backward compatibility, **except** in
>   the following circumstances:
>   - An API was marked as EXPERIMENTAL upon its introduction.
>   - An API was marked as DEPRECATED in the initial MAJOR release.
>   - An API is inherently flawed and cannot provide correct or secure
>     behavior.

### What actually happens

An exhaustive `gorelease` analysis of 102 consecutive version pairs
(v1.15.0 → v1.79.1) reveals:

| Metric | Count |
|--------|-------|
| Total consecutive version pairs analyzed | 102 |
| Pairs flagged incompatible by gorelease | **102 (100%)** |
| Pairs where the *only* issue is the `Version` constant | 58 (57%) |
| Pairs with **real** API-breaking changes | **44 (43%)** |

The "EXPERIMENTAL" exception has become a blanket exemption. Core
subsystems have remained "experimental" for their entire multi-year
existence:

| Package | Years "Experimental" | Used By |
|---------|---------------------|---------|
| `resolver` | 9+ years | etcd, Kubernetes, Consul |
| `balancer` | 9+ years | etcd, custom LB implementations |
| `stats/opentelemetry` | 2+ years | Kubernetes, OTel Go |
| `grpc.ServeHTTP` | 8+ years | etcd (cmux-based serving) |

These are not experimental features by any reasonable definition. They
are the load-bearing extension points of gRPC in Go, depended upon by
critical infrastructure. The "experimental" label is a legal fiction
that lets grpc-go break them at will while claiming semver compliance.

### Categories of real breaks

| Category | Occurrences | Example |
|----------|-------------|---------|
| Exported symbol removed | 605 | `Address.Type: removed` (v1.58.0) |
| Package removed | 79 | `grpc/go_vet: package removed` (v1.16.0) |
| Method added to interface | 38 | `SubConn.Shutdown: added` (v1.58.0) |
| Struct lost comparability | 13 | `DoneInfo: old is comparable, new is not` (v1.16.0) |
| Function signature changed | many | `Picker.Pick` signature rewrite (v1.30.0) |
| Protobuf XXX_ methods removed | ~450 | protobuf v2 migration in v1.33.2 |

Breaking changes have shipped in **patch releases**:
- v1.33.1 → v1.33.2: 458 incompatible changes (protobuf migration)
- v1.52.0 → v1.52.1: package renamed/removed
- v1.64.0 → v1.64.1: `metadata.MD.String` method removed

---

## 4. Documented Downstream Harm

### etcd / Kubernetes

etcd, the distributed key-value store underpinning every Kubernetes
cluster, has been repeatedly broken by grpc-go:

- **v1.71.0 (April 2025)**: A runtime panic caused by grpc-go comparing
  an incomparable `map[string]interface{}` in `resolver.Address.Metadata`.
  The maintainer response: *"The Metadata field is in an experimental
  package. [...] If you are using gRPC APIs that are clearly marked as
  experimental, you need to consider yourself experimental."* (etcd-io/etcd#19700)

- **Multi-year migration effort**: etcd issue #15145, open since January
  2023, tracks the effort to remove all experimental grpc-go API usage.
  As of 2026, etcd still depends on experimental resolver, balancer, and
  service config APIs because no stable alternatives exist.

### OpenTelemetry Collector

- The `grpc.Dial` → `grpc.NewClient` migration broke forward proxy
  support (`HTTP_PROXY`/`HTTPS_PROXY`). The Collector had to **revert
  back to the deprecated `grpc.Dial`** (open-telemetry/opentelemetry-go#5976).
  The fix wasn't completed until v1.71.0 — 8 months after `Dial` was
  deprecated. Users were stuck between a deprecated API and a broken one.

- `stats.InPayload.Data` was removed in v1.66.0 without notice. The
  OTel stats handler depended on it.

- `encoding.GetCodec` behavior changed in v1.66.0, breaking Istio's xDS
  bootstrap.

### Broader ecosystem

- **Teleport**, **google-cloud-go**, and others also had to revert the
  `NewClient` migration.
- **ALPN enforcement** in v1.56.0 / v1.58.0 broke AWS PrivateLink, Talos
  OS, NGINX proxies, and Argo CD — all legitimate production
  configurations that didn't negotiate ALPN through intermediary
  infrastructure.
- **ConnectRPC** (buf.build/connect) was explicitly created as an
  alternative to grpc-go, citing API instability and complexity as
  motivating factors.

### Community response

From GitHub issue #3798 (Twilio SendGrid):

> "You don't get to claim to 'use semver' but ignore parts you don't
> like. [...] This broke our MTA build process at Twilio SendGrid."

The issue was closed the same day it was opened.

---

## 5. The Contrast

The fundamental difference is in how each project treats its downstream
users:

| Aspect | OpenTelemetry | grpc-go |
|--------|--------------|---------|
| **Experimental APIs** | Kept at v0.x with honest signaling | Marked with godoc comment inside v1.x modules |
| **Interface evolution** | Sealed interfaces + functional options, or companion interfaces | Methods added to interfaces directly, breaking all implementations |
| **Breaking changes** | Require deprecation periods, migration paths, feature gates | Shipped in minor/patch releases with comment-only "deprecation" |
| **Stability graduation** | Formal process with criteria (code owners, review rates, testing, docs) | No graduation path; APIs remain "experimental" for 9+ years |
| **User impact** | Actively minimized; tooling verifies compatibility | Acknowledged but deprioritized; users told to vendor or accept breakage |
| **Governance** | Multi-stakeholder (CNCF, multiple companies) | Single-team (Google gRPC team) |

### What grpc-go could do differently

The patterns in OpenTelemetry's component interface RFC (PR #14532)
directly address grpc-go's most common categories of breakage:

1. **Interface method additions** (38 occurrences): Use sealed
   interfaces with functional options, or open interfaces with companion
   types. Never add methods to interfaces that external code implements.

2. **Symbol removal** (605 occurrences): Graduate experimental APIs to
   stable after reasonable production exposure. Provide multi-release
   deprecation with compile-time migration aids (type aliases, wrapper
   functions).

3. **Struct comparability losses** (13 occurrences): Accept that adding
   fields to exported structs risks comparability breakage. Use accessor
   methods on opaque types instead of exported struct fields.

4. **The "eternal experimental" problem**: Adopt a stability graduation
   model like the Collector's. If an API has been in production use by
   major projects for 5+ years, it is not experimental — call it what
   it is and commit to stability.

---

## 6. Why This Matters for OpenTelemetry

OpenTelemetry depends on grpc-go at multiple levels:

- The **Go SDK's OTLP exporter** uses grpc-go to ship telemetry data.
- The **Collector** uses grpc-go for its gRPC receiver and exporter
  components, and for middleware extension interfaces.
- The **stats/opentelemetry** package in grpc-go itself provides
  native OTel instrumentation for gRPC — but it has been "experimental"
  since introduction in v1.66.0.
- **Kubernetes** depends on both etcd (which depends on grpc-go) and
  OpenTelemetry, creating diamond dependency problems where grpc-go
  version conflicts cascade.

Every grpc-go breaking change risks propagating through this dependency
graph into production observability pipelines and Kubernetes clusters.
OpenTelemetry cannot simply "vendor" grpc-go — its modules are consumed
by thousands of downstream projects that bring their own grpc-go
versions.

The OpenTelemetry project's investment in safe interface evolution
patterns (sealed interfaces, `<Method>Func` types, companion
interfaces, graduated stability levels) is a direct response to the
reality that critical dependencies like grpc-go do not provide the
stability guarantees that Go's ecosystem expects. By building these
patterns into its own APIs, OpenTelemetry ensures that *it* will not
inflict the same harm on *its* downstream users — even as it continues
to absorb that harm from grpc-go.

---

## References

- [gorelease analysis (FINDINGS.md)](#part-ii-quantitative-api-compatibility-analysis) — Quantitative
  analysis of all 102 grpc-go version pairs
- [Scored report (SCORED_REPORT.md)](./CASE_STUDIES.md) — Severity
  scoring for each release pair
- [Evidence document (EVIDENCE.md)](./CASE_STUDIES.md) — GitHub issues,
  downstream impact, community responses
- [grpc-go versioning policy](https://github.com/grpc/grpc-go/blob/master/Documentation/versioning.md)
- [OTel Go VERSIONING.md](https://github.com/open-telemetry/opentelemetry-go/blob/main/VERSIONING.md)
- [OTel Go CONTRIBUTING.md](https://github.com/open-telemetry/opentelemetry-go/blob/main/CONTRIBUTING.md)
- [OTel Collector component stability](https://github.com/open-telemetry/opentelemetry-collector/blob/main/docs/component-stability.md)
- [Component interface guidelines RFC (PR #14532)](https://github.com/open-telemetry/opentelemetry-collector/pull/14532)
- [GopherCon 2019: Detecting Incompatible API Changes](https://github.com/gophercon/2019-talks/blob/master/JonathanAmsterdam-DetectingIncompatibleAPIChanges/slides.pdf)

---

# Part II: Quantitative API Compatibility Analysis


Exhaustive `gorelease` analysis of every consecutive semver tag pair in
`google.golang.org/grpc` from v1.15.0 (first tag with `go.mod`) through v1.65.0.

## Summary

| Metric | Count |
|--------|-------|
| Total consecutive version pairs analyzed | 102 |
| Pairs flagged incompatible by gorelease | **102 (100%)** |
| Pairs where the **only** incompatibility is the `Version` constant | 58 (57%) |
| Pairs with **real** API-breaking changes (beyond `Version`) | **44 (43%)** |

Every single release is flagged because grpc-go exports a `Version` string
constant (`const Version = "1.X.Y"`) that changes with every release. gorelease
correctly flags constant value changes as incompatible (a constant's value could
be used in an array type literal, making a value change a compile error). This is
**not a bug in gorelease** — it's technically correct — but it's a false positive
from a practical standpoint. Nobody uses `grpc.Version` in an array size.

Filtering out the `Version` constant noise, **43% of all version bumps still
contain real, substantive API breaks**.

## Is the `Version` constant a gorelease bug?

**No.** The [apidiff README](https://pkg.go.dev/golang.org/x/exp/apidiff)
explicitly explains why constant value changes are flagged:

> A change to the value of a constant can break compatibility if the value is
> used in an array type:
> ```go
> const C = 1       // old
> const C = 2       // new
> var a [C]int = [1]int{} // fails with new
> ```
> Changes to constant values are rare, and determining whether they are
> compatible or not is better left to the user, so the tool reports them.

The `Version` constant is a string, and this particular risk doesn't apply to
string constants (you can't use a string in an array type). So arguably this is
an **overly conservative detection** — it flags all constant value changes
regardless of type. A refinement would be to only flag integer constant value
changes. But as-is, it's working as designed.

## Categories of Real Breaking Changes

Across all 102 pairs, the real (non-Version) incompatible changes break down as:

| Category | Occurrences | Example |
|----------|-------------|---------|
| Exported symbol removed | 605 | `Address.Type: removed` (v1.58.0) |
| Package removed | 79 | `grpc/go_vet: package removed` (v1.16.0) |
| Method added to interface (breaks implementors) | 38 | `SubConn.Shutdown: added` (v1.58.0) |
| Struct lost comparability | 13 | `DoneInfo: old is comparable, new is not` (v1.16.0) |
| Function signature changed | many | `Picker.Pick` signature rewrite (v1.30.0) |
| Protobuf XXX_ methods removed | ~450 | protobuf v2 migration in v1.33.2 |

## Highlighted Examples

### 1. Patch release removes a package (v1.52.0 → v1.52.1)

```
# google.golang.org/grpc/balancer/grpclb/grpclbstate
## incompatible changes
package removed
```

A package was renamed from `grpclbstate` to `state` **in a patch release**.
The new `grpc/balancer/grpclb/state` package was added as a compatible change,
but the removal of the old import path is a hard compile break for consumers.

### 2. Method removed from metadata.MD in a patch (v1.64.0 → v1.64.1)

```
# google.golang.org/grpc/metadata
## incompatible changes
MD.String: removed
```

A method was **removed from a core type** in a patch release.

### 3. Massive protobuf regeneration (v1.33.1 → v1.33.2)

458 real incompatible changes in a **patch** release. The protobuf v1→v2
migration removed all `XXX_DiscardUnknown`, `XXX_Marshal`, `XXX_Merge`,
`XXX_Size`, `XXX_Unmarshal` methods and `XXX_NoUnkeyedLiteral`,
`XXX_sizecache`, `XXX_unrecognized` fields from generated types across ~15
packages. While these are protobuf implementation details that users shouldn't
depend on, they are technically exported API.

### 4. Core API overhaul (v1.29.1 → v1.30.0)

67 real breaking changes in one minor release. Major removals from the root
`grpc` package:
```
Address: removed
Balancer: removed
BalancerConfig: removed
RoundRobin: removed
WithBalancer: removed
```
Plus complete rewrites of `balancer.Picker.Pick` signature, `base.NewBalancerBuilder`,
and more.

### 5. Struct comparability breaks (v1.15.0 → v1.16.0)

```
# google.golang.org/grpc/balancer
## incompatible changes
DoneInfo: old is comparable, new is not
PickOptions: old is comparable, new is not
```

Adding fields with non-comparable types (maps, slices, func fields) to structs
that were previously comparable breaks any code using `==` on those structs. This
happened repeatedly across the v1.x line.

### 6. Interface method additions (v1.57.2 → v1.58.0)

```
# google.golang.org/grpc/balancer
## incompatible changes
SubConn.Shutdown: added
```

Adding a method to an exported interface without an unexported method is an
incompatible change because any external implementation of that interface will
fail to satisfy it. grpc-go does this regularly.

### 7. Function signature changes in interop (v1.61.2 → v1.62.0)

26 functions in `grpc/interop` had `context.Context` prepended to their
parameter lists — a mass signature rewrite.

### 8. Exported types changing underlying protobuf type (v1.33.1 → v1.33.2)

```
OtherChannelzSecurityValue.Value: changed from
  github.com/golang/protobuf/proto.Message to
  google.golang.org/protobuf/runtime/protoiface.MessageV1
```

The protobuf module migration changed the concrete types of exported struct fields.

## Minor Releases Without Real API Breaks

When excluding the `Version` constant, these minor version bumps were API-compatible:

- v1.35.1 → v1.36.0
- v1.38.1 → v1.39.0
- v1.39.1 → v1.40.0
- v1.42.0 → v1.43.0
- v1.43.0 → v1.44.0
- v1.46.2 → v1.47.0
- v1.48.0 → v1.49.0
- v1.49.0 → v1.50.0
- v1.53.0 → v1.54.0

So roughly **9 out of ~50 minor releases** (18%) managed to avoid real API breaks.

## Conclusions

1. **gorelease is not buggy** — it correctly identifies real incompatible changes.
   The `Version` constant flagging is technically correct but practically noisy
   for string constants.

2. **grpc-go routinely ships breaking changes under v1.x.** 43% of all releases
   (including patches!) contain real API breaks beyond the `Version` constant.

3. **The breaks are not limited to obscure packages.** Core types like
   `balancer.SubConn`, `resolver.Address`, `metadata.MD`, and the root `grpc`
   package itself have had removals and signature changes in minor and patch
   releases.

4. **Protobuf regeneration is a major source of churn.** The v1.33.2 patch alone
   had 458 incompatible changes from the proto v1→v2 migration.

5. **grpc-go treats "v1.x" as a rolling development version**, not a semver
   stability guarantee. Their [compatibility policy](https://github.com/grpc/grpc-go#readme)
   acknowledges this pragmatic approach — they prioritize protocol compatibility
   and provide deprecation notices, but don't treat the Go API surface as frozen.

---

# Part III: Why Not Just Use Connect?

Buf Technologies created [ConnectRPC](https://connectrpc.com/) in June
2022, explicitly citing grpc-go's instability as a motivating factor.
Connect is real, it's in production, it's now a CNCF sandbox project,
and it deserves a serious comparison.

## What Connect Is

Connect is a **ground-up rewrite** of RPC for Go (and now TypeScript,
Swift, Kotlin, and Python). `connect-go` is approximately 4,000 lines
of code — compared to grpc-go's ~130,000 — built on `net/http` rather
than a custom HTTP/2 implementation. Handlers implement `http.Handler`;
clients wrap `http.Client`. It supports three wire protocols (gRPC,
gRPC-Web, and Connect's own HTTP/1.1-friendly protocol) and is
interoperable at the wire level with any standard gRPC server or client.

Buf uses Connect in production — they've "completely replaced grpc-go
with connect-go" in the Buf CLI and Schema Registry.

## Connect's Strengths

- **Simplicity.** 30x less code. One package. A handful of options
  instead of nearly a hundred. The generated code is designed to be
  human-readable.
- **Standard library foundation.** Built on `net/http`, so it composes
  with the entire Go HTTP ecosystem: routers, middleware, TLS
  configuration, HTTP/2 — none of the isolation problems that grpc-go
  creates.
- **Browser and HTTP/1.1 support.** The Connect protocol is
  POST-only JSON-or-binary over standard HTTP. You can call a Connect
  service with `curl | jq`. No translating proxy required.
- **Semver commitment.** "Once we release v1.0, we'll never break your
  builds." They shipped v1.0 and have followed through.
- **CNCF governance.** ConnectRPC was donated to the CNCF as a sandbox
  project, providing some vendor neutrality. Governance is documented,
  RFCs are public, maintainer process is defined.

## Connect's Limitations

- **Not a drop-in replacement.** Different API, different import
  paths, different code generator (`protoc-gen-connect-go` vs
  `protoc-gen-go-grpc`), different generated code. Migrating from
  grpc-go to Connect is a rewrite, not a version bump.
- **Feature gap.** No built-in xDS, no custom resolvers or balancers,
  no channelz, no stats handler framework. Connect is deliberately
  minimal — which is a feature for simple use cases and a blocker for
  complex ones.
- **Smaller ecosystem.** The universe of grpc-go interceptors,
  middleware, and tooling (grpc-gateway, go-grpc-middleware, grpcurl,
  etc.) doesn't carry over. Some have Connect equivalents; many don't.
- **CNCF sandbox, not graduated.** Sandbox is the earliest CNCF stage.
  Long-term governance trajectory is still developing.

## The Commercial Context

Connect is open source (Apache 2), but it exists within a commercial
ecosystem. Buf Technologies is a VC-funded company whose revenue comes
from two products:

1. **Buf Schema Registry (BSR)** — a hosted Protobuf schema registry
   with tiered pricing ($0.50/type/month for Teams, $5.00/type/month
   + $3,000/month minimum for Pro, custom for Enterprise). Dependency
   management, generated SDKs, breaking change detection, remote
   plugins.

2. **Bufstream** — a drop-in Kafka replacement that stores to
   S3-compatible object storage as Apache Iceberg tables, with
   built-in Protobuf schema enforcement via the BSR. Positioned as
   8x lower cloud cost than Apache Kafka.

The commercial incentive chain is transparent: Connect makes Protobuf
RPC accessible and pleasant → more teams adopt Protobuf → more teams
need schema management → BSR monetizes schema management. Bufstream
extends the same chain into event streaming. Connect is the top of a
funnel.

This is not inherently problematic — many healthy open source projects
have commercial backing. But it shapes Connect's trajectory in ways
worth noting:

- **Connect's design optimizes for Buf's use case.** Buf builds
  developer tooling around Protobuf schema management. They don't
  need xDS load balancing, custom resolvers, or channelz debugging —
  so Connect doesn't have them. Teams that need those features can't
  use Connect.
- **The CNCF donation mitigates but doesn't eliminate single-vendor
  risk.** Buf employees are likely the majority of Connect maintainers.
  The governance is documented and open, but the project's roadmap
  aligns with Buf's commercial priorities.
- **Connect's existence validates the _diagnosis_ but prescribes a
  different _treatment_.** Buf looked at grpc-go's instability and
  concluded the whole thing needed replacing. We look at the same
  problem and conclude only the packaging needs fixing.

## How stablerpc-go Differs

| | Connect | stablerpc-go |
|---|---|---|
| **Approach** | Ground-up rewrite | Repackaging of existing code |
| **Migration cost** | Full rewrite of gRPC code | Change import paths + protoc plugin |
| **API compatibility** | New API, new codegen | Same API, forked codegen (`protoc-gen-stablerpc-go`) |
| **Ecosystem** | New ecosystem needed | Existing ecosystem carries over |
| **Feature surface** | Minimal by design | Full grpc-go feature set preserved |
| **Wire compatibility** | gRPC + gRPC-Web + Connect | gRPC (identical to upstream) |
| **Stability mechanism** | Small codebase, careful stewardship | Multi-module semver, gorelease enforcement |
| **xDS, resolvers, balancers** | Not supported | Supported (as v0.x modules) |
| **Commercial backing** | Buf Technologies (VC-funded) | None |

The fundamental difference is scope of ambition. Connect answers the
question: *"What if we redesigned RPC for Go from scratch?"*
stablerpc-go answers a narrower question: *"What if grpc-go told the
truth about what is stable and what is not?"*

**One cost is shared.** A major argument against Connect is that it
requires a different protoc plugin (`protoc-gen-connect-go` instead of
`protoc-gen-go-grpc`). stablerpc-go has the same problem:
`protoc-gen-go-grpc` generates imports for `google.golang.org/grpc`,
so we need a forked plugin (`protoc-gen-stablerpc-go`) that generates
`go.stablerpc.io/grpc` imports instead. Any project that changes the
module path — whether by rewriting the API or repackaging it —
inherits this migration cost. The difference is degree: Connect's
plugin generates a completely different API (different types, different
patterns), while stablerpc-go's plugin generates *identical code* with
different import paths. But the protoc pipeline change is real in both
cases, and we should be honest about that rather than pretending
"change import paths only" tells the whole story for users who
generate service stubs. (See [STABLERPC.md §4, Decision 5](../../STABLERPC.md)
for the full protoc plugin design.)

## Why Connect Doesn't Solve the OTel Problem

The OTel ecosystem — the specific transmission vector problem described
in [STABLERPC.md §2](../../STABLERPC.md) — cannot migrate to Connect. The
Collector and SDK are deeply integrated with grpc-go internals: custom
name resolution, stats handlers, transport credentials, interceptor
chains, the `protoc-gen-go-grpc` generated service interfaces. This
isn't incidental complexity — it's the nature of being a *framework*
that wraps gRPC. etcd, Kubernetes, and Teleport face similar
constraints.

For these projects, Connect is not an option. The code they need to
stabilize is *grpc-go's code*, not a replacement for it. stablerpc-go
addresses this by keeping the code identical and fixing only the module
structure — the one thing that makes honest semver impossible under the
current packaging.

Projects that are starting fresh, or whose gRPC usage is simple enough
to rewrite, should evaluate Connect seriously. For the existing
ecosystem trapped in grpc-go's dependency graph, stablerpc-go is the
intervention that doesn't require a rewrite.

## Community Reception

Connect's [launch on Hacker News](https://news.ycombinator.com/item?id=31584555)
(June 2022, 308 points) is worth reading in full. The thread reveals
both the genuine enthusiasm for a grpc-go alternative and the fault
lines that define where Connect fits — and where it doesn't.

### The Pain Is Real

The strongest theme in the thread is relief. People who have struggled
with grpc-go recognize the problems Connect describes and respond
viscerally:

> "I worked with gRPC extensively, and when I read this article I went
> 'yes! finally!' because this directly touches on two of my chronic
> pain points." — `@silverlyra`

> "Can I say *finally* !!" — `@misterpigs`

> "It always felt like gRPC was solving Google problems, heck that's
> (probably) what the g stands for. Connect is for the rest of us."
> — `@mf192`

> "I worked with the author of buf at Uber. He's brilliant. You should
> use his stuff." — `@voz_`

This is the voice of an ecosystem that has been waiting for *somebody*
to acknowledge the problem. Four years of accumulated frustration
with grpc-go's instability, complexity, and Google-centric design
priorities, released in a single thread.

### The Chesterton's Fence Argument

The most interesting pushback came from `@jeffbee`, who invoked
Chesterton's fence — the principle that you shouldn't tear down a
fence until you understand why it was built:

> "Excluding comments, grpc-go is 130 thousand lines of hand-written
> code. It has dozens of subpackages, nearly a hundred configuration
> options, and bespoke name resolution and load balancing mechanisms.
> In short: what's the deal with all these fences, and who the hell
> was 'Chesterton'?"

`@paulgb` gave the best reply: "To abuse Chesterton's analogy a bit,
I suspect that some of the fences only keep in google-shaped sheep.
Sometimes the best way to find out which fences are necessary is to
tear them all down."

This exchange captures the core tension. grpc-go's 130K lines aren't
*arbitrary* complexity — much of it serves Google's internal
requirements: xDS service mesh integration, custom name resolution for
their infrastructure, channelz debugging for fleet-wide diagnostics,
load balancing algorithms tuned to hyperscale deployments. But for
everyone outside Google, these fences constrain without protecting.

Connect's answer is to tear the fences down and build a smaller yard.
stablerpc-go's answer is to label which fences are load-bearing (v1.x)
and which are decorative (v0.x), so you know which ones you can lean
on.

### The Performance Question

Several commenters raised performance concerns:

> "Mostly because grpc-go's implementation is about 5-10x faster than
> net/http." — `@steeve`, on why grpc-go uses its own HTTP/2 stack

This is a real tradeoff. grpc-go's custom HTTP/2 implementation exists
for a reason: Google needs the performance. Connect inherits whatever
performance `net/http` provides, which is slower for pure gRPC
workloads but sufficient for most use cases. Neither project has
published comprehensive benchmarks comparing the two.

This matters for the stablerpc-go case because we *preserve* grpc-go's
custom HTTP/2 implementation. There is no performance tradeoff — it's
the same code.

### The Ecosystem Lock-in Concern

`@bmon` raised a concern that echoes the commercial analysis above:

> "At my company we would love to use buf but can't: because of the
> BSR. We already pay shitloads for our VCS — we don't want to pay
> for another product that does the same thing."

And `@bnajdecki` asked directly:

> "How strongly does connect rely on gRPC? Because it sounds like it's
> easy to lock in to buf's ecosystem."

Buf's `@akshayshah` [responded](https://news.ycombinator.com/item?id=31584555)
that Connect fully supports the gRPC protocol, so you can always
migrate back to `grpc-go` one piece at a time. This is technically
true — wire compatibility means interop works. But it understates the
practical friction: different generated code, different interceptor
model, different API surface. A migration *from* Connect back to
grpc-go is comparable in effort to the original migration *to* Connect.

### The "Just Use REST" Contingent

A significant portion of the thread (`@yashap`, `@stoicjumbotron`,
and others) questioned whether gRPC is worth the complexity at all:

> "The simplest, best solution in almost all cases is RESTful json/HTTP
> APIs. There's really no need for gRPC for the rest of us, it's just
> unnecessary complexity." — `@yashap`

This perspective is valid for many teams but misses why gRPC exists in
the first place: strongly typed service contracts, efficient binary
serialization, bidirectional streaming, and cross-language code
generation. These aren't luxuries for projects like OTel, etcd, or
Kubernetes — they're requirements. The question isn't whether to use
gRPC, but which Go implementation to use.

### The Twirp and DRPC Comparison

The thread also highlighted two other gRPC alternatives:

- **[Twirp](https://github.com/twitchtv/twirp)** (Twitch) — similar
  philosophy to Connect (simple, HTTP-based, Protobuf RPC) but
  predates it and lacks streaming support. Connect's `@akshayshah`
  [acknowledged Twirp](https://news.ycombinator.com/item?id=31584555)
  as "great" and positioned Connect's advantage as supporting the
  gRPC and gRPC-Web protocols in addition to its own, giving access
  to the broader gRPC ecosystem.

- **[DRPC](https://storj.github.io/drpc/)** (Storj) — a
  stripped-down gRPC-compatible alternative. `@koeng` noted that DRPC
  "doesn't actually support gRPC generally — you can't connect with
  a python client to the go DRPC server."

Both reinforce the same point: the Go community has repeatedly tried
to escape grpc-go's complexity. Connect is the most successful attempt,
but it's the third or fourth project to try — and each one requires
abandoning the existing ecosystem.

### What the Thread Reveals

The HN thread is a snapshot of a community divided into three camps:

1. **Teams that can migrate to Connect** — starting fresh, using
   simple unary RPCs, don't need xDS or custom resolvers. For them,
   Connect is genuinely better. This is Buf's target market.

2. **Teams that can't migrate** — deeply integrated with grpc-go
   internals, framework-level usage, can't rewrite. etcd, OTel,
   Kubernetes, Teleport. For them, Connect is irrelevant. This is
   stablerpc-go's target.

3. **Teams that question gRPC entirely** — would prefer REST/JSON
   or a simpler RPC mechanism. Neither Connect nor stablerpc-go
   addresses their concern, and that's fine — not every problem is
   our problem.

The thread's 308 upvotes confirm that grpc-go's instability is a
widely felt pain point. But the diversity of responses — from "just
use REST" to "we need xDS" — shows why no single alternative can
serve the entire community. Connect chose to serve camp 1. We chose
to serve camp 2.
