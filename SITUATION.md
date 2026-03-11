# The grpc-go Compatibility Problem and OpenTelemetry's Response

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

- [gorelease analysis (FINDINGS.md)](./FINDINGS.md) — Quantitative
  analysis of all 102 grpc-go version pairs
- [Scored report (SCORED_REPORT.md)](./SCORED_REPORT.md) — Severity
  scoring for each release pair
- [Evidence document (EVIDENCE.md)](./EVIDENCE.md) — GitHub issues,
  downstream impact, community responses
- [grpc-go versioning policy](https://github.com/grpc/grpc-go/blob/master/Documentation/versioning.md)
- [OTel Go VERSIONING.md](https://github.com/open-telemetry/opentelemetry-go/blob/main/VERSIONING.md)
- [OTel Go CONTRIBUTING.md](https://github.com/open-telemetry/opentelemetry-go/blob/main/CONTRIBUTING.md)
- [OTel Collector component stability](https://github.com/open-telemetry/opentelemetry-collector/blob/main/docs/component-stability.md)
- [Component interface guidelines RFC (PR #14532)](https://github.com/open-telemetry/opentelemetry-collector/pull/14532)
- [GopherCon 2019: Detecting Incompatible API Changes](https://github.com/gophercon/2019-talks/blob/master/JonathanAmsterdam-DetectingIncompatibleAPIChanges/slides.pdf)
