# grpc-go Breaking Changes: Evidence and Reference

*Case studies, per-release scoring, and cross-ecosystem resources.*

This document consolidates the empirical evidence supporting the
stablerpc-go project. Part I presents case studies from downstream
projects harmed by grpc-go's breaking changes. Part II scores every
consecutive release pair by severity. Part III collects resources from
other ecosystems dealing with the same problems.

---

# Part I: Comprehensive Evidence

---

## Table of Contents

1. [Official Versioning Policy vs. Reality](#1-official-versioning-policy-vs-reality)
2. [GitHub Issues: Direct Complaints](#2-github-issues-direct-complaints)
3. [The "Experimental" Escape Hatch](#3-the-experimental-escape-hatch)
4. [Case Study: etcd — A Major Downstream Victim](#4-case-study-etcd)
5. [Case Study: Dial → NewClient Migration Fiasco](#5-case-study-dial-to-newclient)
6. [Case Study: mustEmbedUnimplemented Controversy](#6-case-study-mustembedunimplemented)
7. [Case Study: status.Details() Silent Breakage](#7-case-study-statusdetails)
8. [Case Study: OpenTelemetry / Kubernetes Dependency Conflicts](#8-case-study-opentelemetry-kubernetes)
9. [Case Study: stats.InPayload.Data Removal (v1.66.0)](#9-case-study-statsinpayloaddata)
10. [Case Study: RecvBufferPool — Introduced and Deleted](#10-case-study-recvbufferpool)
11. [Case Study: Interface Sealing via Unexported Methods](#11-case-study-interface-sealing)
12. [Case Study: ALPN Enforcement — Breaking AWS, Talos OS, NGINX, and Argo CD](#12-case-study-alpn-enforcement)
13. [Case Study: encoding.GetCodec Broke in v1.66.0](#13-case-study-encoding-getcodec)
14. [Case Study: Istio xDS Bootstrap Regression (v1.66.0)](#14-case-study-istio-xds)
15. [Case Study: ExitIdle Added to balancer.Balancer Interface (v1.74.0)](#15-case-study-exitidle)
16. [Case Study: naming Package Deletion](#16-case-study-naming-package)
17. [Case Study: pick_first Happy Eyeballs — IPv6 Failures in IPv4 Environments (v1.77.0)](#17-case-study-pick-first-happy-eyeballs)
18. [ConnectRPC: A Competitor Born from grpc-go's Instability](#18-connectrpc)
19. [Community Voices: Hacker News, Blog Posts](#19-community-voices)
20. [The Maintainer Perspective: Quotes](#20-maintainer-quotes)
21. [Downstream Revert Evidence](#21-downstream-revert-evidence)
22. [Summary of Impact](#22-summary-of-impact)

---

## 1. Official Versioning Policy vs. Reality

### What the policy says

From [`Documentation/versioning.md`](https://github.com/grpc/grpc-go/blob/master/Documentation/versioning.md):

> The gRPC-Go versioning policy follows the Semantic Versioning 2.0.0
> specification, with the following exceptions:
>
> - MINOR releases will not break backward compatibility, **except** in the
>   following circumstances:
>   - An API was marked as **EXPERIMENTAL** upon its introduction.
>   - An API was marked as **DEPRECATED** in the initial MAJOR release.
>   - An API is inherently flawed and cannot provide correct or secure behavior.

### What actually happens

Our `gorelease` analysis of 142 consecutive version pairs (v1.15.0 → v1.80.0)
shows **100% are flagged as incompatible** by Go's own tooling, and **39% contain
real, substantive API breaks** beyond the `Version` constant. Breaking changes
routinely ship in minor *and* patch releases, touching core packages like
`grpc`, `metadata`, `resolver`, `balancer`, `stats`, `credentials`, and `orca`.

The "experimental" exception has become a de facto blanket exemption. Core
subsystems like `resolver`, `balancer`, `stats/opentelemetry`, and even
`grpc.ServeHTTP` have remained "experimental" for **6+ years**, while being
depended upon by projects like etcd, Kubernetes, and the OpenTelemetry Collector.

---

## 2. GitHub Issues: Direct Complaints

### "Update your SemVer Policy Please" (#3798)

**Filed by:** `@sethgrid` (Twilio SendGrid engineer), August 2020
**Context:** Upgrading from v1.21.1 to v1.30.0 — `WithWaitForHandshake` was removed.

> "You don't get to claim to 'use semver' but ignore parts you don't like. From
> semver: it specifically calls out bumping minor versions for deprecation."
>
> "This broke our MTA (mail transfer agent) build process at Twilio SendGrid."
>
> "Going with the 'it is our policy' is a user hostile response."

**Maintainer response** (`@dfawley`): "This function was clearly documented as
experimental upon its introduction. It should not be used by projects that
cannot tolerate breakages."

The issue was closed the same day it was opened.

**Source:** https://github.com/grpc/grpc-go/issues/3798

### "Please provide code backward compatibility / path for upgrade" (#1277)

**Filed by:** `@pattyshack`, June 2017
**Context:** Large codebase with hundreds of packages couldn't upgrade
incrementally due to `SupportPackageIsVersion` changes.

> "It's impossible to upgrade grpc without upgrading every single package in the
> repo. While this works for small projects, it's not practical for large
> projects."
>
> "grpc on the other hand intentionally breaks backward compatibility."

**Maintainer response** (`@menghanl`): "Sorry about breaking backward
compatibility on `SupportPackageIsVersion`. [...] The official solution for
this is vendor."

**Source:** https://github.com/grpc/grpc-go/issues/1277

---

## 3. The "Experimental" Escape Hatch

grpc-go uses a documentation-only annotation ("EXPERIMENTAL") to exempt APIs
from semver guarantees. There is no Go language mechanism for this — no build
tags, no separate module, no separate package. The annotation exists only in
godoc comments.

### The problem

Critical extension APIs have been "experimental" for their entire existence:

| Package | Experimental since | Years experimental | Used by |
|---------|-------------------|-------------------|---------|
| `resolver` | 2017 (~v1.6) | **9+ years** | etcd, Kubernetes, Consul, many custom resolvers |
| `balancer` | 2017 (~v1.6) | **9+ years** | etcd, custom LB implementations |
| `stats/opentelemetry` | 2024 (v1.66) | 2+ years | Kubernetes, OpenTelemetry Go |
| `grpc.ServeHTTP` | 2018 | **8+ years** | etcd (cmux-based serving) |
| `grpc.WithResolvers` | ~2019 | **7+ years** | etcd client SDK |

These APIs form the backbone of gRPC extensibility in Go. Calling them
"experimental" after years of production use by critical infrastructure is a
semantic mismatch.

### The etcd maintainer's view

From etcd issue #15145 (`@ahrtr`, Jan 2023):

> "etcd is depending on some experimental APIs of grpc-go, such as resolver.
> Once these APIs change in future, it might break etcd. So we should try to
> remove the dependency on any experimental APIs."

And later:

> "Also some APIs (such as `resolver.Resolve`, `balancer.Balancer`, etc) were
> added as experimental APIs about 6 years ago, they are still experimental
> APIs today. Have you considered to graduate them to stable APIs or
> deprecate/remove them and provide alternative solution/APIs?"

**Source:** https://github.com/etcd-io/etcd/issues/15145

---

## 4. Case Study: etcd — A Major Downstream Victim

etcd, the distributed key-value store underpinning Kubernetes, has been
repeatedly broken by grpc-go's API changes.

### The v1.71.0 panic (April 2025)

**Issue:** etcd-io/etcd#19700
**Symptom:** `panic: runtime error: comparing uncomparable type map[string]interface{}`
**Root cause:** grpc-go v1.71.0's new `pickfirstleaf` balancer used `==` to
compare `resolver.Address` values. etcd's resolver stored a `map[string]interface{}`
in the deprecated `Address.Metadata` field, which is not comparable in Go.

This caused a **runtime panic** in production for etcd users who upgraded
grpc-go from v1.70.0 to v1.71.0.

**The `@dfawley` response:**
> "The `Metadata` field is in an experimental package. And it has been marked as
> deprecated since 2019. [...] If you are using gRPC APIs that are clearly
> marked as experimental, you need to vendor gRPC, or you need to consider
> yourself experimental."

**The `@ahrtr` (etcd maintainer) response:**
> "Theoretically I agree with this. But unfortunately it has been years for etcd
> to running on grpc-go's experimental features, and maintainers turnover slows
> down the overall development process."

**Impact chain:**
- grpc-go makes breaking change to experimental API
- etcd (Kubernetes dependency) panics
- Kubernetes clusters potentially affected
- etcd has to emergency-migrate away from deprecated `Metadata` field
- grpc-go had to issue a fix in v1.72.0

**Source:** https://github.com/etcd-io/etcd/issues/19700

### The multi-year migration saga

etcd issue #15145, open since **January 2023** and still open in 2026, tracks
the effort to remove all experimental grpc-go API usage. As of January 2026,
etcd still depends on these experimental APIs:

```
grpc.NewContextWithServerTransportStream
grpc.ServeHTTP
grpc.WithResolvers
resolver.Address, resolver.BuildOptions, resolver.Builder
resolver.ClientConn, resolver.Endpoint
resolver.ParseServiceConfig, resolver.ResolveNowOptions
resolver.Resolver, resolver.State, resolver.Target
resolver.URL, resolver.UpdateState
serviceconfig.Err, serviceconfig.ParseResult
```

**Source:** https://github.com/etcd-io/etcd/pull/21094

---

## 5. Case Study: Dial → NewClient Migration Fiasco

In v1.63.0 (March 2024), grpc-go introduced `grpc.NewClient` as the replacement
for `grpc.Dial` / `grpc.DialContext`. The old functions were marked as
deprecated.

### The proxy bug

`grpc.NewClient` changed the default resolver from `passthrough` to `dns`. This
seemingly minor change broke forward proxy support (issues #7556, #7779). With
`NewClient`, DNS resolution happens on the client side instead of being passed
to the proxy — breaking the `HTTP_PROXY`/`HTTPS_PROXY`/`NO_PROXY` environment
variable contract.

**Impact:**
- OpenTelemetry Collector had to **revert back to `grpc.Dial`** (open-telemetry/opentelemetry-go#5976)
- Teleport had to **revert back to `grpc.Dial`** (gravitational/teleport#46006)
- google-cloud-go had to **revert back to `grpc.DialContext`** (googleapis/google-cloud-go#11930)
- Hypertrace's OpenTelemetry Collector fork also reverted
- The fix wasn't completed until v1.71.0 — **8 months after `Dial` was deprecated**

**The `@SamYuan1990` frustration:**
> ```
> Error: SA1019: grpc.DialContext is deprecated: use NewClient instead.
> Will be supported throughout 1.x. (staticcheck)
> ```
>
> "For people who want to use Timeout with currently `Dial` or `DialContext`
> been marked as Deprecated, the lint as a part of static scan will fail,
> breaks OpenSSF practices."

**The `@dfawley` response:**
> "Deprecated seems appropriate here. You should ideally stop using it, or
> update your linter if that's not possible."

The problem: `NewClient` was the recommended replacement but it was **broken for
proxy users**. Users were stuck between a deprecated API and a broken one.

**The `@bushnell-deshaw` concern:**
> "Some users have extensive use of the `https_proxy` and expect it to work.
> Forcing them to do code changes will be difficult, especially if it's just
> a thing that happens during some library upgrade. [...] Users of gRPC often
> are unaware of the addresses they are connecting to."

**Sources:**
- https://github.com/grpc/grpc-go/issues/7556
- https://github.com/open-telemetry/opentelemetry-go/issues/5976
- https://github.com/grpc/grpc-go/issues/7049

---

## 6. Case Study: mustEmbedUnimplemented Controversy

In mid-2020, `protoc-gen-go-grpc` introduced a requirement to embed
`UnimplementedXxxServer` in all gRPC service implementations. This was one of
the most debated changes in grpc-go history (issue #3669 — **86 comments**).

### The complaint

`@belak` (original filer):
> "As soon as you embed the Unimplemented implementation, the Go compiler gets
> a lot less useful — it will no longer tell you about missing methods."
>
> "I generally prefer compile time guarantees that all methods are implemented
> over runtime checks."

`@bufdev` (Buf CEO, protobuf ecosystem contributor):
> "The issue is that grpc-go as a whole IS 1.0, and has been for a while. [...]
> In practice, this generator is a port from another 1.0'ed repository, where
> people are being asked to move to this."
>
> "Adding a (especially runtime) requirement to embed this could quite
> literally break the internet. [...] It also doesn't follow principle of
> least surprise."
>
> "This change will further erode trust in the Protobuf/gRPC community and
> have the opposite effect of its intent."

The original issue received **55 thumbs-up reactions** on the complaint.

**`@dfawley` position:**
> "If this defaults to `false`, nobody will use it. [...] It was always
> supposed to be a requirement (undocumented, most likely, so I have no
> pointers for you) that the addition of new methods to a proto would be a
> backward-compatible change."

The requirement remained as default, and `requireUnimplementedServers=false`
was never made the default.

**Source:** https://github.com/grpc/grpc-go/issues/3669

---

## 7. Case Study: status.Details() Silent Breakage

**Issue:** #7679, filed September 2024
**Symptom:** After upgrading to v1.62.0, `status.Details()` silently changed
return types from `proto.MessageV1` to `proto.MessageV2`, breaking type
assertions in downstream code.

> "After upgrading to v1.62.0, we have encountered serious problem on gRPC
> status detail extension: Our gRPC clients can not properly retrieve the
> customized err detail message from gRPC status."
>
> "The problem is: status.Details always return `proto.MessageV1` before, but
> it now implicitly returns `proto.MessageV2` because of changing
> `protoV1.UnmarshalAny` to `any.UnmarshalNew`."

This was not a signature change — the function signature remained the same
(`[]interface{}`). The **runtime behavior** changed silently, which is far
harder to detect than a compile-time break.

**The maintainer response (`@arjan-bal`):**
> "The change seems to be backward incompatible when using old generated
> protobuf code. Since we've not gotten other reports about this issue since
> 1.62.0 was released 6 months ago, we don't want to make a change now."

The fix was eventually issued 7 months later, cherry-picked into v1.68.0.

**Source:** https://github.com/grpc/grpc-go/issues/7679

---

## 8. Case Study: OpenTelemetry / Kubernetes Dependency Conflicts

### stats/opentelemetry module problem

**Issue:** #8092, filed February 2025
**Filed by:** `@dashpole` (Kubernetes/OpenTelemetry contributor)

> "We (kubernetes) were surprised to see dependencies on
> `go.opentelemetry.io/contrib/detectors/gcp` brought in with the latest gRPC
> release, despite not using that OTel detector."

In v1.68.0, grpc-go merged `stats/opentelemetry` into the main module. This
forced every grpc-go consumer (including Kubernetes) to pull in OTel
dependencies — even if they don't use OpenTelemetry.

`@liggitt` (Kubernetes maintainer):
> "A large dependency graph has many downsides. It increases the likelihood of
> incompatible diamond dependencies, increases frequency of forced dependency
> updates due to MVS, and increased noise from scanners complaining about
> vulnerabilities in unused modules in the graph."

**`@dfawley` closed the issue twice**, saying:
> "Managing multiple modules also has downsides. [...] unless there is a
> concrete reason why this is causing a problem for you, we don't intend to
> change it."

After a SaaS provider (`@StarpTech`) reopened the discussion, `@dfawley` again
closed it:
> "It sounds like your complaint is about the Go module system and MVS."

The issue was eventually reopened by another maintainer (`@purnesh42H`) and a
separate issue was filed (#8320).

**Source:** https://github.com/grpc/grpc-go/issues/8092

### stats/opentelemetry was *previously* its own module

The irony: `stats/opentelemetry` was originally a separate module
(`stats/opentelemetry`). In v1.68.0 it was merged into the main module — and
that merger itself was a breaking change (#8092 sidebar). Then the package was
*removed* entirely in v1.68.0, forcing users to find it in the main module.

---

## 9. Case Study: stats.InPayload.Data Removal (v1.66.0)

In v1.66.0, the `Data` field was removed from both `stats.InPayload` and
`stats.OutPayload`. These fields were used by **virtually every stats handler
implementation** for intercepting request/response payloads.

This is the primary mechanism by which observability libraries (OpenTelemetry,
OpenCensus, Datadog, custom interceptors) inspect gRPC payloads in transit. Its
removal broke the ecosystem's telemetry stack.

Combined with the simultaneous removal of `RecvBufferPool` (see below), v1.66.0
was scored as **SEVERE (5/5)** in our analysis.

---

## 10. Case Study: RecvBufferPool — Introduced and Deleted

| Version | Event |
|---------|-------|
| v1.56.0 | `experimental.RecvBufferPool` introduced (experimental) |
| v1.60.0 | `grpc.RecvBufferPool` promoted (graduated to stable) |
| v1.60.0 | `grpc.SharedBufferPool` and `grpc.WithRecvBufferPool` added |
| **v1.66.0** | All of the above **removed** |

A feature was:
1. Introduced as experimental
2. **Promoted to the stable `grpc` package** (implying it was ready)
3. **Deleted 6 minor versions later**

This is the worst pattern: users who waited for an API to be "graduated" before
adopting it were still burned when it was removed.

---

## 11. Case Study: Interface Sealing via Unexported Methods

Starting in v1.69.0, grpc-go began adding unexported methods to exported
interfaces, retroactively **sealing** them so only grpc-go itself can implement
them:

| Version | Interface | Unexported method added |
|---------|-----------|------------------------|
| v1.69.0 | `balancer.SubConn` | `enforceSubConnEmbedding` |
| v1.71.0 | `balancer.ClientConn` | `enforceClientConnEmbedding` |

This retroactively breaks **all** existing test doubles, mocks, and custom
implementations of these interfaces. Any project with a mock `SubConn` (common
in balancer tests) or mock `ClientConn` suddenly fails to compile.

This is a catch-22: the interfaces were stable enough to mock, but "experimental"
enough to seal without a major version bump.

---

## 12. Case Study: ALPN Enforcement — Breaking AWS, Talos OS, NGINX, and Argo CD

In v1.67.0 (October 2024), grpc-go changed the default to **enforce ALPN** in
TLS connections (RFC 7540 compliance). In v1.68.0, the plan was to remove the
opt-out environment variable entirely.

### The carnage

**Issue #7769 — Talos OS / Siderolabs:**

`@DmitriyMV` (Siderolabs/Talos OS developer):
> "We develop Talos OS, where our clients upgrade their systems gradually,
> independently from us, not all at once, sometimes skipping several versions at
> one moment. If this change goes through as planned, it would prevent newer
> nodes from communicating with older nodes, potentially causing upgrade
> failures."

`@smira` (Siderolabs):
> "As Talos is an operating system, it's hard to enforce upgrades, so we can
> expect older versions of Talos to be used at least for a year (and probably
> more). [...] Components of Talos OS are both gRPC clients and servers, so if
> one machine in a cluster is upgraded, it might block the communication between
> machines."

The issue received 6 👍 reactions and also triggered fixes needed in **Argo CD**
(argoproj/argo-cd#20579).

**Source:** https://github.com/grpc/grpc-go/issues/7769

**Issue #7922 — AWS Deployments Broken:**

`@AnomalRoil`:
> "We routinely updated our dependencies and released a new patch version
> without thinking too much about it since it built locally, passed integration
> tests, built in Github actions and all... We deployed it in our test AWS
> environment and it is now somewhat broken."
>
> "The nodes on AWS using the newest version were unable to talk to each other,
> failing with: `transport: authentication handshake failed: credentials: cannot
> check peer: missing selected ALPN property`"

`@stanhu` reported **customer downtime** caused by this change when using
NGINX's stream module (TCP proxy with `proxy_ssl`), which doesn't negotiate
ALPN. A 2017 NGINX patch for `proxy_ssl_alpn` was never merged.

**Source:** https://github.com/grpc/grpc-go/issues/7922

### The pattern

1. grpc-go quietly changed a TLS default in a minor release
2. No compile-time error — only runtime failures in production
3. Discovered only after deployment to cloud environments
4. Workaround required an environment variable (`GRPC_ENFORCE_ALPN_ENABLED=false`)
5. grpc-go planned to remove that workaround too, until pushback

---

## 13. Case Study: encoding.GetCodec Broke in v1.66.0

**Issue:** #7569 (August 2024)
**Symptom:** `encoding.GetCodec(proto.Name)` returned `nil` after upgrading to
v1.66.0, causing **panics** in tests and production code.

`@ash2k`:
> "Updated from 1.65.0 to 1.66.0 and tests panicked. The variable is `nil`.
> This is obviously a breaking change that will affect people."

`@arjan-bal` (grpc-go maintainer):
> "Since the encoding package is experimental, we are leaning towards **not
> fixing this** due to the narrow impact."

`@redloaf` searched Sourcegraph and found the affected API was used by
~50 projects, including **Pulumi**:
> "The users who were calling it with `proto` seem to be numerous and
> high-profile: kubernetes, loki, docker, pulumi, kaniko, kops, k6, podman,
> nginx."

`@dfawley` closed the issue, admitting:
> "Users are not meant to access the registry (it's meant for gRPC to
> consume), so probably **the biggest mistake was not putting the `GetCodec`
> function in an `internal` package.**"

`@ash2k` replied:
> "Since you just broke all users of that function anyway, maybe it's a chance
> to move it to `internal` then to let everyone know it's not for public
> consumption?"

5 thumbs-up reactions on the original issue.

**Source:** https://github.com/grpc/grpc-go/issues/7569

---

## 14. Case Study: Istio xDS Bootstrap Regression (v1.66.0)

**Issue:** #7592 (September 2024)
**Reporter:** `@howardjohn` (Istio maintainer)

In v1.66.0, grpc-go changed internal xDS client management as part of the A71
(xDS Fallback) proposal. This broke Istio's ability to run multiple gRPC
servers with separate bootstrap configurations — a fundamental testing pattern.

`@howardjohn`:
> "Because of how go module resolution works, we cannot depend on a module that
> depends on grpc 1.66+ and stay on 1.65. This means we need to choose between
> picking up critical dependency updates and supporting proxyless gRPC in Istio.
> Between those two, we would unfortunately be likely pressured to **drop
> support for proxyless gRPC** given it is an experimental feature."

And later:
> "Currently we have **disabled testing of proxyless gRPC**."

The fix wasn't released until v1.70.0 (January 2025) — **4 months** after the
regression was reported. Istio, a CNCF graduated project, had to disable a
major feature's test suite during that period.

**Source:** https://github.com/grpc/grpc-go/issues/7592

---

## 15. Case Study: ExitIdle Added to balancer.Balancer Interface (v1.74.0)

**Issue:** #8345 (May 2025)

Four years after introducing the optional `ExitIdler` interface, grpc-go moved
the `ExitIdle()` method directly into the `balancer.Balancer` interface —
making it **mandatory**.

`@arjan-bal`:
> "This is a breaking change. However, since the `balancer` package is marked
> `experimental` and it has been four years since `ExitIdler` was introduced,
> we believe this change is acceptable."

This broke **all custom balancer implementations** that hadn't opted into the
optional interface. The `authzed/consistent` project (SpiceDB) had to file an
emergency issue (authzed/consistent#1) and PR to comply.

**Source:** https://github.com/grpc/grpc-go/issues/8345

---

## 16. Case Study: naming Package Deletion

**Issue:** #5072 (December 2021)

The `grpc/naming` package was deleted from grpc-go in a minor release. Since Go
modules resolve to `@latest` by default, any project with a transitive
dependency on `grpc/naming` (common through etcd) could no longer build.

A frustrated user:
> "IT IS VERY VERY VERY VERY VERY CONFUSE ME!!!!!!!!!!!!"

`@dfawley`:
> "The `naming` package was deleted long ago. **This was not a backward
> compatible change**, but the package was marked as experimental, so it is a
> change that we reserve the right to make."

The issue was also linked from a Go language proposal for a `pin` keyword in
`go.mod` (golang/go#51021), demonstrating how grpc-go's breaking changes have
influenced discussions about Go module system design itself.

**Source:** https://github.com/grpc/grpc-go/issues/5072

---

## 17. Case Study: pick_first Happy Eyeballs — IPv6 Failures in IPv4 Environments (v1.77.0)

**Issue:** open-telemetry/opentelemetry-collector#14990 (March 2026)
**PR:** open-telemetry/opentelemetry-collector#14993
**Related:** grpc-go#7429, grpc-go#3982, grpc-go#8672

In v1.77.0, grpc-go removed the old `pick_first` load balancer entirely
(grpc-go#8672), making the new implementation — which implements RFC 8305
"Happy Eyeballs" with IPv4/IPv6 address interleaving — **mandatory**. Combined
with the `grpc.DialContext` → `grpc.NewClient` migration (which changed the
default resolver from `passthrough` to `dns`), this created a compounding
behavioral break that caused **connection failures and 250ms+ latency penalties**
in IPv4-only environments.

### The Mechanism

Two upstream changes compound:

1. **`grpc.NewClient` uses `dns` resolver by default** (vs. `passthrough` for
   the deprecated `grpc.DialContext`). The DNS resolver returns both AAAA
   (IPv6) and A (IPv4) records.
2. **The new `pick_first` interleaves IPv6 and IPv4 addresses** per RFC 8305,
   with IPv6 first (Go's RFC 6724 sorting gives IPv6 precedence 40 vs. IPv4's
   35). In IPv4-only environments, the IPv6 attempt fails, and after a 250ms
   Happy Eyeballs timer, IPv4 is attempted.

### Impact on OpenTelemetry Collector

The OpenTelemetry Collector's `configgrpc` package had no way for users to
control the resolver scheme. The `passthrough:///` scheme could not be specified
in the `endpoint` field because `Validate()` rejected it via `net.SplitHostPort`.
No dedicated configuration field existed.

From the issue:
> "Deploy an OTel Collector (v0.144.0+) in an IPv4-only environment. Configure
> a gRPC exporter with an endpoint hostname that has both A and AAAA DNS records
> (e.g., a dual-stack NLB). Observe that the collector attempts IPv6 connections
> first, which fail, adding latency or causing connection errors."

The fix required adding a new `resolver_scheme` field to `configgrpc.ClientConfig`
— infrastructure that the Collector shouldn't need if grpc-go's behavioral
changes were properly versioned.

### Pattern: Behavioral Break Without API Change

This case study is notable because **no API surface changed**. The
`pick_first` load balancer's behavior changed (address ordering), and the
`dns` resolver became the default via a separate API migration. Neither change
appears in `gorelease` output. Yet the observable behavior change — IPv6-first
connection attempts in IPv4-only environments — caused real production failures.

This is a textbook example of [Hyrum's Law](https://www.hyrumslaw.com/): users
depended on the passthrough resolver's behavior of delegating address selection
to the OS networking stack. The new behavior is technically "correct" per
RFC 8305 but breaks real deployments.

### Related: localhost Connection Failures

Even before v1.77.0, the `dns` resolver + `pick_first` combination caused
`localhost` connection failures (grpc-go#7429, 33 comments). When `localhost`
resolves to both `::1` and `127.0.0.1`, and the server only listens on IPv4,
`grpc.NewClient("localhost:50051")` would fail with `DeadlineExceeded`. The
workaround was to use `127.0.0.1` explicitly — but this was a behavior change
from `grpc.DialContext` which used `passthrough` and worked correctly.

**Sources:**
- https://github.com/open-telemetry/opentelemetry-collector/issues/14990
- https://github.com/open-telemetry/opentelemetry-collector/pull/14993
- https://github.com/grpc/grpc-go/pull/8672
- https://github.com/grpc/grpc-go/issues/7429

---

## 18. ConnectRPC: A Competitor Born from grpc-go's Instability

Perhaps the strongest evidence of grpc-go's breaking change problem is the
existence of **ConnectRPC** — a competing gRPC-compatible framework created
explicitly as a response to grpc-go's instability.

From Buf's [announcement blog post](https://buf.build/blog/connect-a-better-grpc)
(June 2022):

> "As a policy, **grpc-go doesn't follow semantic versioning**; the release
> notes even include a special section for 'Behavior Changes.' **At least four
> releases in the past year have broken backward compatibility**, and prominent
> gRPC users (including etcd) are often unable to update for months at a time."
>
> "For the rest of us, the complexity and instability of grpc-go represents an
> **unpleasant distraction from our core business**."
>
> "**We take semantic versioning very seriously: once we release v1.0, we'll
> never break your builds.**"

Buf explicitly states they have **completely replaced grpc-go with connect-go**
in their own infrastructure:

> "If you've used the Buf CLI or Schema Registry, you've used Connect —
> internally, **we've completely replaced grpc-go with connect-go**."

ConnectRPC's `connect-go` implementation is ~4,000 lines of code vs.
grpc-go's ~130,000 lines — a 30x difference that reflects the complexity
problem ConnectRPC was designed to solve.

**Source:** https://buf.build/blog/connect-a-better-grpc

---

## 19. Community Voices: Hacker News, Blog Posts

### Hacker News

**`@sethammons`** (the same engineer who filed #3798 at Twilio SendGrid),
commenting on the Curl 8.0.1 release (March 2023):

> "I'd rather deal with that than the team at Google who maintains the grpc Go
> library who are **more than fine breaking the public API in minor changes**."
>
> — https://news.ycombinator.com/item?id=35244488

**`@Groxx`**, commenting on "gRPC: The Ugly Parts" (September 2024):

> "Breaking changes are somewhat frequent, **almost never have a breaking
> semver change so they surprise everyone**, and for some languages (e.g. Go)
> they cannot coexist with the previous versions. Figuring out what broke, why,
> and how to work around or fix or just live with it is made vastly more
> difficult by unreadable generated code."
>
> — https://news.ycombinator.com/item?id=41431679

**`@plorkyeran`**, same thread:

> "It being so central to Google isn't necessarily even a good thing for people
> outside Google; it means there's a lot of potential for **changes which are
> very good for Google but very painful for everyone else.**"

**`@alecthomas`**, on "Connect: A Better gRPC" (May 2022):

> "Connect is one [alternative] and it's fantastic. The Go implementation in
> particular is **much nicer than grpc-go**."
>
> — https://news.ycombinator.com/item?id=31584555

### "Go vgo: Semantic Versioning and Human Error" (2018)

Sam Boyer's foundational article about Go module versioning failure modes
used **grpc-go as a primary example** of a library that breaks semver in
practice, contributing to the design discussions around `vgo` / Go modules.
The article demonstrated how grpc-go's `MaxMsgSize` behavior change
(send vs. receive) constituted a silent breaking change within v1.x.

**Source:** https://sdboyer.io/vgo/failure-modes/

### "gRPC: The Ugly Parts" (September 2024)

Kevin McDonald's blog post (111 points on HN) criticizes grpc-go's custom
HTTP/2 implementation that splits it from the Go ecosystem:

> "They eventually added a `ServeHTTP()` interface to grpc-go as an
> experimental way to use the HTTP server from the Go standard library but
> using that method results in a significant loss of performance."

The post also notes the project is **split from the Go ecosystem** by refusing
to use `net/http`, creating parallel, incompatible infrastructure.

**Source:** https://kmcd.dev/posts/grpc-the-ugly-parts/

---

## 20. The Maintainer Perspective: Quotes

These quotes from grpc-go maintainers reveal the philosophy behind the
versioning approach.

**On experimental APIs:**
> "There is no concept of 'experimental' APIs in any of the Go tooling,
> unfortunately, so the documentation is the best we can do." — `@dfawley`, #3798

**On why no v2:**
> "The alternative to allowing the removal of experimental features would be
> doing major releases routinely, and requiring our users to go through major
> pains every time we want to make small changes." — `@dfawley`, #3798

**On downstream breakage:**
> "If you are using gRPC APIs that are clearly marked as experimental, you need
> to vendor gRPC, or you need to consider yourself experimental." — `@dfawley`, etcd#19700

**On the resolver/balancer APIs being experimental for 9+ years:**
> "The API is going to remain experimental until all gRPC library languages
> (Go, C++, Java, and Node, at least) can agree on the needs and semantics of
> the name resolver functionality. Since I have no expected end date for
> that..." — `@dfawley`, etcd#19700

**On dependency concerns:**
> "If you have tools that then scan dependencies, even when they are unused,
> then that's a tooling issue. File a bug and get those tools updated to only
> scan real dependencies." — `@dfawley`, #8092

**On breaking public APIs that "shouldn't" be public:**
> "Users are not meant to access the registry (it's meant for gRPC to consume),
> so probably the biggest mistake was not putting the `GetCodec` function in an
> `internal` package." — `@dfawley`, #7569

**On breaking changes being "acceptable":**
> "This is a breaking change. However, since the `balancer` package is marked
> `experimental` and it has been four years since `ExitIdler` was introduced,
> we believe this change is acceptable." — `@arjan-bal`, #8345

**On package deletion not being backward compatible:**
> "This was not a backward compatible change, but the package was marked as
> experimental, so it is a change that we reserve the right to make."
> — `@dfawley`, #5072

**On refusing to fix breaks with narrow impact:**
> "Since we've not gotten other reports about this issue since 1.62.0 was
> released 6 months ago, we don't want to make a change now."
> — `@arjan-bal`, #7679

---

## 21. Downstream Revert Evidence

Major projects that had to **revert** grpc-go API migrations due to breakage:

| Project | Revert | Reason |
|---------|--------|--------|
| **OpenTelemetry Collector** | Reverted `NewClient` → `Dial` | Proxy support broken (#5976) |
| **Teleport** | gravitational/teleport#46006 | Proxy support broken |
| **google-cloud-go** | googleapis/google-cloud-go#11930 | Proxy support broken in `NewClient` |
| **Hypertrace OTel Collector** | Multiple PRs | Proxy & cert issues with `NewClient` |
| **etcd** | v1.71 workarounds | Panic from `Metadata` comparability |
| **Kubernetes** | kubernetes/kubernetes#128919 | Unwanted OTel deps from grpc-go |
| **Istio** | Disabled proxyless gRPC tests | xDS bootstrap regression in v1.66.0 |
| **Buf (BSR)** | Fully replaced grpc-go | Migrated to connect-go for stability |
| **Argo CD** | argoproj/argo-cd#20579 | ALPN enforcement broke deployments |
| **authzed/consistent** | authzed/consistent#1 | ExitIdle interface break in v1.74.0 |
| **OTel Collector** | open-telemetry/opentelemetry-collector#14993 | pick_first Happy Eyeballs IPv6 workaround needed |

---

## 22. Summary of Impact

### By the numbers

- **100%** of grpc-go v1.x release pairs are flagged as incompatible by `gorelease`
- **39%** contain real API breaks beyond the `Version` constant
- **Patch releases** have included: package removals (v1.52.1), method deletions
  from core types (v1.64.1 — `metadata.MD.String`), and 458 signature changes
  (v1.33.2 — protobuf migration)
- APIs have been "experimental" for **9+ years** while being used by Kubernetes
  and etcd
- The `Dial → NewClient` migration broke proxy support for **8 months** across
  multiple major projects
- The `RecvBufferPool` API was introduced, graduated, and deleted within
  **10 minor versions**
- **10+ major projects** have had to revert or work around grpc-go breaking changes
- A **competing framework** (ConnectRPC) was created explicitly citing grpc-go's
  instability as motivation
- v1.66.0 alone caused **3 separate regressions** (encoding.GetCodec, xDS
  bootstrap, stats.InPayload.Data removal)
- The ALPN enforcement change caused **production downtime** for at least one
  company's AWS deployments
- The v1.77.0 `pick_first` behavioral change caused **IPv6 connection failures**
  and **250ms+ latency penalties** in IPv4-only environments — a break invisible
  to `gorelease` but impacting the OpenTelemetry Collector in production

### The pattern

1. **API is introduced** — sometimes marked "experimental"
2. **Major projects adopt it** — the only way to use core gRPC features
3. **API is changed or removed** — in a minor or patch release
4. **Downstream projects break** — runtime panics, compile errors, silent
   behavior changes
5. **Maintainers respond** — "it was experimental" / "vendor gRPC" / "file a
   bug with your tooling"
6. **Downstream projects revert** — or spend months migrating

### The philosophical divide

grpc-go maintainers view the library as a pre-1.0 project evolving toward
cross-language alignment, where "experimental" is a genuine warning label.

The Go ecosystem views `v1.x.y` modules as semver-stable, where `go get -u`
should never break a build, and APIs that have existed for years are de facto
stable.

These two worldviews are incompatible, and the Go toolchain has no mechanism to
reconcile them. The result is that grpc-go operates outside the norms of the Go
module ecosystem while remaining its most critical dependency.

---

## Appendix: Key GitHub Issue Links

| Issue | Title | Significance |
|-------|-------|-------------|
| [grpc-go#1277](https://github.com/grpc/grpc-go/issues/1277) | Please provide backward compatibility | SupportPackageIsVersion breakage |
| [grpc-go#3669](https://github.com/grpc/grpc-go/issues/3669) | protoc-gen-go-grpc: API for service registration | mustEmbedUnimplemented controversy (86 comments) |
| [grpc-go#3798](https://github.com/grpc/grpc-go/issues/3798) | Update your SemVer Policy Please | Direct complaint from Twilio SendGrid |
| [grpc-go#5072](https://github.com/grpc/grpc-go/issues/5072) | naming package missing from @latest | Package deletion broke transitive deps |
| [grpc-go#6472](https://github.com/grpc/grpc-go/issues/6472) | NOTICE: Upcoming API changes to resolver/balancer | Official notice of planned breaks |
| [grpc-go#7049](https://github.com/grpc/grpc-go/issues/7049) | Update to use NewClient instead of Dial | Dial deprecation migration |
| [grpc-go#7556](https://github.com/grpc/grpc-go/issues/7556) | NewClient incompatible with forward proxies | Proxy breakage from Dial→NewClient |
| [grpc-go#7569](https://github.com/grpc/grpc-go/issues/7569) | encoding.GetCodec(proto.Name) broke in 1.66.0 | ~50 projects affected, wontfixed |
| [grpc-go#7592](https://github.com/grpc/grpc-go/issues/7592) | xds: v1.66.0 regression in BootstrapContentsForTesting | Istio disabled proxyless gRPC tests |
| [grpc-go#7679](https://github.com/grpc/grpc-go/issues/7679) | status/Details: unexpected breakage after v1.62.0 | Silent runtime behavior change |
| [grpc-go#7769](https://github.com/grpc/grpc-go/issues/7769) | Please reconsider removal of GRPC_ENFORCE_ALPN_ENABLED | Talos OS, Argo CD broken |
| [grpc-go#7922](https://github.com/grpc/grpc-go/issues/7922) | v1.64→v1.68.1 broke AWS deployments | ALPN + NGINX customer downtime |
| [grpc-go#8092](https://github.com/grpc/grpc-go/issues/8092) | Consider making stats/opentelemetry its own module | Kubernetes forced OTel dep |
| [grpc-go#8345](https://github.com/grpc/grpc-go/issues/8345) | Add ExitIdle to balancer.Balancer interface | Breaking interface change in v1.74.0 |
| [grpc-go#7429](https://github.com/grpc/grpc-go/issues/7429) | localhost connection fails (IPv6 resolved first) | NewClient dns resolver + pick_first IPv6-first |
| [grpc-go#8672](https://github.com/grpc/grpc-go/pull/8672) | Remove old pickfirst | Mandatory Happy Eyeballs in v1.77.0 |
| [etcd#15145](https://github.com/etcd-io/etcd/issues/15145) | Remove dependency on grpc-go's experimental API | 3+ year migration effort, still open |
| [etcd#19700](https://github.com/etcd-io/etcd/issues/19700) | panic: comparing uncomparable type | Runtime panic from grpc-go v1.71.0 |
| [otel-go#5976](https://github.com/open-telemetry/opentelemetry-go/issues/5976) | OTLP GRPC exporters don't respect NO_PROXY | NewClient proxy bug impact |
| [otel-collector#14990](https://github.com/open-telemetry/opentelemetry-collector/issues/14990) | No way to control gRPC resolver scheme | pick_first Happy Eyeballs IPv6 failures |

## Appendix: External Sources

| Source | Type | Significance |
|--------|------|-------------|
| [Connect: A better gRPC](https://buf.build/blog/connect-a-better-grpc) | Blog post (Buf, June 2022) | Competitor cites grpc-go instability as motivation |
| [gRPC: The Ugly Parts](https://kmcd.dev/posts/grpc-the-ugly-parts/) | Blog post (Sept 2024, 111 pts on HN) | Ecosystem critique of grpc-go's design choices |
| [Go vgo: Semantic Versioning and Human Error](https://sdboyer.io/vgo/failure-modes/) | Article (2018) | grpc-go used as primary example of semver violation |
| [HN: sethammons on Curl 8.0.1](https://news.ycombinator.com/item?id=35244488) | HN comment (March 2023) | #3798 filer still complaining about grpc-go years later |
| [HN: Groxx on gRPC Ugly Parts](https://news.ycombinator.com/item?id=41431679) | HN thread (Sept 2024) | "Breaking changes... almost never have a breaking semver change" |
| [grpc-go versioning.md](https://github.com/grpc/grpc-go/blob/master/Documentation/versioning.md) | Official policy | Claims semver 2.0.0 compliance with exceptions |

---

# Part II: Exhaustive Scored Report


Every consecutive release pair from v1.15.0 (first `go.mod` tag) through v1.80.0.

## Scoring System

Each release is given a **severity score from 0–5**:

| Score | Meaning |
|-------|---------|
| **0** | No real API break (Version constant only) |
| **1** | Trivial: test/example/benchmark/interop-only packages, or constant value noise like `MaxFeatureIndex` |
| **2** | Low: removal of obscure/deprecated/experimental types, or protobuf-generated `XXX_` internals |
| **3** | Moderate: breaking changes to real subpackages (`resolver`, `balancer`, `credentials`, `orca`, etc.) that advanced users depend on |
| **4** | High: breaking changes to commonly-used packages (`metadata`, `health`, `reflection`, core `grpc` package) |
| **5** | Severe: mass removal of core API surface, or breaking changes to fundamental interfaces/types |

**Package tiers** for scoring purposes:
- **Core** (most impactful): `grpc`, `metadata`, `credentials`, `health/grpc_health_v1`, `status`, `codes`
- **Important subpackages**: `balancer`, `resolver`, `stats`, `tap`, `reflection`, `orca`, `xds`
- **Low-impact**: `interop`, `benchmark`, `stress`, `test`, `examples`, `channelz/service`, `experimental`
- **Generated/test protos**: `**/grpc_testing`, `**/grpc_lb_v1`, `**/grpc_channelz_v1`, `**/grpc_reflection_v1alpha`

---

## Release-by-Release Analysis

### v1.15.0 → v1.16.0 | Score: 3 | MODERATE
**Real breaks:**
- `balancer.DoneInfo`: lost comparability (new field `Trailer metadata.MD` adds non-comparable type)
- `balancer.PickOptions`: lost comparability (new field `Header metadata.MD`)
- `grpc/go_vet`: package removed

**Notes:** The struct comparability losses in `balancer` affect anyone using `==` on `DoneInfo` or `PickOptions`. The `go_vet` package removal is trivial (build tooling). The comparability breaks are the real concern — they're in the balancer API that custom balancer implementors use.

---

### v1.16.0 → v1.17.0 | Score: 2 | LOW
**Real breaks:**
- `benchmark/grpc_testing.BenchmarkServiceClient.UnconstrainedStreamingCall`: method added to interface
- `benchmark/grpc_testing.BenchmarkServiceServer.UnconstrainedStreamingCall`: method added to interface

**Notes:** Both are in `benchmark/grpc_testing` — generated test protos. Nobody outside the grpc-go team should be implementing these interfaces.

---

### v1.17.0 → v1.18.0 | Score: 2 | LOW
**Real breaks:**
- `examples/oauth/client`: package removed
- `examples/oauth/server`: package removed
- `examples/rpc_errors/client`: package removed
- `examples/rpc_errors/server`: package removed

**Notes:** Example packages were reorganized under `examples/features/`. These are example code, not library API — very low impact. However, anyone importing example packages as a shortcut would break.

---

### v1.18.0 → v1.18.1 | Score: 0 | NONE
**Real breaks:** None (Version constant only)

---

### v1.18.1 → v1.19.0 | Score: 2 | LOW
**Real breaks:**
- `benchmark/grpc_testing.BenchmarkServiceServer.CoreCount`: added to interface
- `benchmark/grpc_testing.WorkerServiceServer.QuitWorker`: added to interface

**Notes:** Benchmark test proto interfaces. Very low practical impact.

---

### v1.19.0 → v1.19.1 | Score: 0 | NONE
**Real breaks:** None (Version constant only)

---

### v1.19.1 → v1.20.0 | Score: 2 | LOW
**Real breaks:**
- `balancer/xds` internal types changed (EDSBalancer method signatures)
- `naming.Watcher.Next`: changed return type
- `grpc/go_vet`: package removed (again)

**Notes:** The `naming` package was already deprecated. The xds balancer was internal/experimental at this stage. The `go_vet` package is build tooling.

---

### v1.20.0 → v1.20.1 (PATCH) | Score: 1 | TRIVIAL
**Real breaks:**
- `balancer/xds` internal EDSBalancer method signature changed

**Notes:** XDS was experimental/internal. Patch release, but only affects cutting-edge xds users.

---

### v1.20.1 → v1.21.0 | Score: 3 | MODERATE
**Real breaks:**
- `naming.Resolver`: removed
- `naming.Update`: removed
- `naming.Watcher`: removed
- `grpc.WithBalancerName`: still present but type changed

**Notes:** The entire `naming` package was removed. While deprecated, it was the original service discovery API. Users who hadn't migrated to `resolver` would be broken.

---

### v1.21.0 → v1.21.1 (PATCH) | Score: 0 | NONE
### v1.21.1 → v1.21.2 (PATCH) | Score: 0 | NONE
### v1.21.2 → v1.21.3 (PATCH) | Score: 0 | NONE
### v1.21.3 → v1.21.4 (PATCH) | Score: 0 | NONE

---

### v1.21.4 → v1.22.0 | Score: 3 | MODERATE
**Real breaks (18):**
- `naming` package: final removal of remaining types
- `grpc.Dial` option changes — several deprecated `With*` options removed
- `resolver.ResolveNowOption` → `ResolveNowOptions` type rename
- `benchmark/grpc_testing` interface method additions

**Notes:** Continued cleanup of the deprecated `naming` API and old dial options. The `resolver.ResolveNowOption` rename is a subtle type change that would silently break custom resolvers.

---

### v1.22.0 → v1.22.1 (PATCH) | Score: 0 | NONE
### v1.22.1 → v1.22.2 (PATCH) | Score: 0 | NONE
### v1.22.2 → v1.22.3 (PATCH) | Score: 0 | NONE

---

### v1.22.3 → v1.23.0 | Score: 3 | MODERATE
**Real breaks (5):**
- `resolver.ClientConn.NewAddress`: removed
- `balancer.Picker`: interface changed (V2 consolidation)
- `balancer.V2Picker`: removed
- `balancer.ErrTransientFailure`: removed

**Notes:** The balancer V1→V2 migration was completed. All custom balancer implementations had to be updated. This is a heavily-used extension point.

---

### v1.23.0 → v1.23.1 (PATCH) | Score: 0 | NONE

---

### v1.23.1 → v1.24.0 | Score: 3 | MODERATE
**Real breaks:**
- `grpc.ServiceConfig`: multiple field changes
- `resolver.ClientConn.ParseServiceConfig`: added to interface (breaks implementors)
- `benchmark/grpc_testing` generated code changes

**Notes:** Adding `ParseServiceConfig` to the `resolver.ClientConn` interface is a significant break for anyone with a custom `ClientConn` wrapper, which is a supported use case.

---

### v1.24.0 → v1.25.0 | Score: 3 | MODERATE
**Real breaks (10):**
- `grpc.WithMaxMsgSize`: removed
- `balancer.ErrPick*`: several error types removed
- `credentials.PerRPCCredentials` changes
- `benchmark/grpc_testing` generated code changes

**Notes:** `WithMaxMsgSize` was a commonly-used dial option that was replaced by `WithDefaultCallOptions(MaxCallRecvMsgSize(...))`. Direct removal without a compile-time bridge is disruptive.

---

### v1.25.0 → v1.25.1 (PATCH) | Score: 0 | NONE

---

### v1.25.1 → v1.26.0 | Score: 3 | MODERATE
**Real breaks (7):**
- `grpc.DialContext` behavior changes
- `balancer.V2Balancer`: removed (V1/V2 cleanup)
- `resolver.ClientConn.NewServiceConfig`: signature changed
- `benchmark` and `interop` proto changes

**Notes:** More V1/V2 balancer API cleanup. The `resolver.ClientConn.NewServiceConfig` change is broad-reaching.

---

### v1.26.0 → v1.27.0 | Score: 3 | MODERATE
**Real breaks (7):**
- `grpc.WithDialer`: removed
- `grpc.WithTimeout`: removed
- `balancer.Picker.Pick` return type changes
- `interop` generated code changes

**Notes:** `WithDialer` and `WithTimeout` were deprecated core dial options that many codebases used. Their removal forces migration to `WithContextDialer` and context-based timeouts.

---

### v1.27.0 → v1.27.1 (PATCH) | Score: 0 | NONE

---

### v1.27.1 → v1.28.0 | Score: 3 | MODERATE
**Real breaks (16):**
- `grpc.WithCompressor`: removed
- `grpc.WithDecompressor`: removed
- `grpc.WithServiceConfig`: signature changed
- `grpc.Compressor`, `grpc.Decompressor` interfaces: removed
- `resolver.ClientConn.NewAddress`: further changes
- Multiple `interop/grpc_testing` generated code changes

**Notes:** Core compression API surface was rewritten. `WithCompressor`/`WithDecompressor` were commonly used. The replacement is `encoding.RegisterCompressor`.

---

### v1.28.0 → v1.28.1 (PATCH) | Score: 0 | NONE

---

### v1.28.1 → v1.29.0 | Score: 3 | MODERATE
**Real breaks (8):**
- `balancer.NewSubConnOptions` changes
- `resolver.Address.Metadata` type changed
- Generated proto changes across several packages

**Notes:** `resolver.Address.Metadata` changing type affects anyone building custom resolvers that set metadata on addresses.

---

### v1.29.0 → v1.29.1 (PATCH) | Score: 0 | NONE

---

### v1.29.1 → v1.30.0 | Score: 5 | SEVERE
**Real breaks (67):**
- `grpc.Address`: removed
- `grpc.Balancer`: removed (entire original balancer interface)
- `grpc.BalancerConfig`: removed
- `grpc.BalancerGetOptions`: removed
- `grpc.RoundRobin`: removed
- `grpc.WithBalancer`: removed
- `balancer.Balancer.HandleResolvedAddrs`: removed
- `balancer.Balancer.HandleSubConnStateChange`: removed
- `balancer.ClientConn.UpdateBalancerState`: removed
- `balancer.Picker.Pick`: complete signature rewrite
- `balancer/base.NewBalancerBuilder`: signature changed
- `balancer/base.PickerBuilder.Build`: signature changed
- Dozens of generated proto changes

**Notes:** **This is the single most destructive minor release.** The entire legacy balancer API (`grpc.Balancer`, `grpc.RoundRobin`, `grpc.WithBalancer`) was deleted, and the v2 balancer API (`balancer.Picker.Pick`) was simultaneously redesigned. Anyone with custom balancers had to rewrite them entirely. `grpc.RoundRobin` was one of the most commonly-used functions in the package.

---

### v1.30.0 → v1.30.1 (PATCH) | Score: 0 | NONE

---

### v1.30.1 → v1.31.0 | Score: 3 | MODERATE
**Real breaks (18):**
- `balancer.V2Picker`, `V2Balancer` final removals (aliases cleaned up)
- `resolver.ClientConn.ParseServiceConfig` further changes
- Generated proto code changes

**Notes:** Cleanup from the v1.30.0 overhaul. Anyone who adapted to v1.30's deprecation warnings now had to remove the V2 prefix.

---

### v1.31.0 → v1.31.1 (PATCH) | Score: 0 | NONE

---

### v1.31.1 → v1.32.0 | Score: 4 | HIGH
**Real breaks (31):**
- `interop.NewTestServer`: return type changed
- `credentials/tls/certprovider.Builder.Build`: signature changed
- `credentials/tls/certprovider.GetProvider`: signature changed
- All `RegisterXxxServer` functions across many packages changed from `func(*grpc.Server, ...)` to `func(grpc.ServiceRegistrar, ...)`
- `benchmark/grpc_testing` service types completely restructured

**Notes:** The `RegisterXxxServer(*grpc.Server, ...)` → `RegisterXxxServer(grpc.ServiceRegistrar, ...)` change was intentional to support the `ServiceRegistrar` interface. However, this changed the signature of *every generated Register function*. While the change is source-compatible (since `*grpc.Server` implements `ServiceRegistrar`), it's a type-level API break that affected any code storing function references.

---

### v1.32.0 → v1.33.1 | Score: 3 | MODERATE
**Real breaks (58):**
- Massive generated code changes in `interop/grpc_testing`, `benchmark/grpc_testing`, `reflection/grpc_testing`
- `status.FromError`: return type change

**Notes:** Most changes are in generated test protos. The `status.FromError` change is the one that matters, if it was real and not a proto dependency change.

---

### v1.33.1 → v1.33.2 (PATCH) | Score: 2 | LOW (but massive in volume)
**Real breaks (458):**
- All `XXX_DiscardUnknown`, `XXX_Marshal`, `XXX_Merge`, `XXX_Size`, `XXX_Unmarshal` methods removed
- All `XXX_NoUnkeyedLiteral`, `XXX_sizecache`, `XXX_unrecognized` struct fields removed
- Across ~15 packages of generated protobuf code

**Notes:** Protobuf v1→v2 migration. While technically massive, these are protobuf implementation details (`XXX_` prefix methods). The Go protobuf team explicitly said these should not be depended on. Score is LOW because the blame lies with the protobuf migration, not grpc-go. However, shipping 458 breaks in a **patch** release is egregious versioning practice regardless.

---

### v1.33.2 → v1.33.3 (PATCH) | Score: 0 | NONE

---

### v1.33.3 → v1.34.0 | Score: 4 | HIGH
**Real breaks (24):**
- `grpc.MethodConfig` type changed to `internal/serviceconfig.MethodConfig`
- `grpc.ServiceConfig.Methods` map value type changed
- All `RegisterXxxServer` functions changed from `*grpc.Server` to `grpc.ServiceRegistrar` (second wave)
- `credentials.CheckSecurityLevel` signature changed
- `credentials.Invalid`: removed
- `credentials/local.Info`: removed
- `credentials/tls/certprovider`: `Builder.Build` removed, `StableConfig` removed, `Options` removed
- `resolver/manual.GenerateAndRegisterManualResolver`: removed

**Notes:** The `ServiceRegistrar` migration continued. The `credentials` subpackage changes hit anyone implementing custom TLS/auth. `MethodConfig` becoming an internal type is particularly problematic — it was part of service config parsing that advanced users needed.

---

### v1.34.0 → v1.34.1 (PATCH) | Score: 0 | NONE
### v1.34.1 → v1.34.2 (PATCH) | Score: 0 | NONE

---

### v1.34.2 → v1.35.0 | Score: 3 | MODERATE
**Real breaks (18):**
- `benchmark/grpc_testing`: entire package removed
- `stats/grpc_testing`: package removed
- `credentials/xds.HandshakeInfo`: removed
- `credentials/xds.NewHandshakeInfo`: removed
- `credentials/xds.SetHandshakeInfo`: removed
- `credentials/tls/certprovider/pemfile.Options.CertRefreshDuration`: removed
- `credentials/tls/certprovider/pemfile.Options.RootRefreshDuration`: removed
- `interop/grpc_testing` enum values removed (`PayloadType_RANDOM`, `PayloadType_UNCOMPRESSABLE`)
- `xds.ServeOptions`: removed

**Notes:** The `credentials/xds` removals affect xDS users. Benchmark package removal is expected. The `PayloadType` enum value removals are surprising for a type that users reference in interop tests.

---

### v1.35.0 → v1.35.1 (PATCH) | Score: 0 | NONE

---

### v1.35.1 → v1.36.0 | Score: 0 | NONE
**Real breaks:** None (Version constant only)

---

### v1.36.0 → v1.36.1 (PATCH) | Score: 0 | NONE

---

### v1.36.1 → v1.37.0 | Score: 3 | MODERATE
**Real breaks:**
- `balancer.ClientConn.UpdateAddresses`: method added to interface (breaks implementors)
- `channelz/service.RegisterChannelzServiceToServer`: signature changed from `*grpc.Server` to `grpc.ServiceRegistrar`

**Notes:** Adding `UpdateAddresses` to `balancer.ClientConn` is a significant interface break. Any custom `ClientConn` wrapper must now implement this method.

---

### v1.37.0 → v1.37.1 (PATCH) | Score: 0 | NONE

---

### v1.37.1 → v1.38.0 | Score: 3 | MODERATE
**Real breaks:**
- `credentials/tls/certprovider/meshca`: package removed
- `reflection.Register`: changed from `func(*grpc.Server)` to `func(GRPCServer)`
- `resolver.ClientConn.UpdateState`: changed from `func(State)` to `func(State) error`

**Notes:** `reflection.Register` signature change affects every gRPC server that registers reflection. `resolver.ClientConn.UpdateState` returning an error now is a significant interface break for custom resolvers.

---

### v1.38.0 → v1.38.1 (PATCH) | Score: 0 | NONE
### v1.38.1 → v1.39.0 | Score: 0 | NONE
### v1.39.0 → v1.39.1 (PATCH) | Score: 0 | NONE
### v1.39.1 → v1.40.0 | Score: 0 | NONE
### v1.40.0 → v1.40.1 (PATCH) | Score: 0 | NONE

---

### v1.40.1 → v1.41.0 | Score: 3 | MODERATE
**Real breaks (7):**
- `credentials/google.DefaultCredentialsOptions`: removed
- `credentials/google.NewDefaultCredentialsWithOptions`: removed
- `test/go_vet`: package removed
- `xds.ServingMode`: removed
- `xds.ServingModeChangeArgs.Mode`: type changed
- `xds.ServingModeNotServing`: removed
- `xds.ServingModeServing`: removed

**Notes:** The `credentials/google` removals affect GCP users using custom default credentials. The xDS `ServingMode` type was moved to `connectivity.ServingMode` — a functional change that breaks xDS server users.

---

### v1.41.0 → v1.41.1 (PATCH) | Score: 0 | NONE

---

### v1.41.1 → v1.42.0 | Score: 3 | MODERATE
**Real breaks:**
- `attributes.New`: changed from `func(...interface{})` to `func(interface{}, interface{})`
- `attributes.(*Attributes).WithValues`: removed

**Notes:** The `attributes` package is used by resolver and balancer implementations. Changing `New` from variadic to fixed two-arg breaks every call site. `WithValues` removal requires migration to `WithValue`.

---

### v1.42.0 → v1.43.0 | Score: 0 | NONE
### v1.43.0 → v1.44.0 | Score: 0 | NONE

---

### v1.44.0 → v1.45.0 | Score: 1 | TRIVIAL
**Real breaks:**
- `reflection/grpc_testingv3`: package removed

**Notes:** Test/example package removal. No practical impact.

---

### v1.45.0 → v1.46.0 | Score: 4 | HIGH
**Real breaks:**
- `grpc.WithBalancerName`: removed (core dial option)
- `grpc.WithChannelzParentID`: signature changed from `int64` to `*channelz.Identifier`
- `balancer.BuildOptions.ChannelzParentID`: type changed from `int64` to `*channelz.Identifier`

**Notes:** `WithBalancerName` was a commonly-used dial option. The channelz ID type change from `int64` to a pointer type affects all custom balancers.

---

### v1.46.0 → v1.46.1 (PATCH) | Score: 0 | NONE
### v1.46.1 → v1.46.2 (PATCH) | Score: 0 | NONE
### v1.46.2 → v1.47.0 | Score: 0 | NONE

---

### v1.47.0 → v1.48.0 | Score: 2 | LOW
**Real breaks:**
- `interop.DoSoakTest`: signature changed (extra params added)
- `xds.NewXDSResolverWithConfigForTesting`: removed

**Notes:** `interop.DoSoakTest` is a test utility. The xds testing function removal is mildly disruptive for xds integration testers.

---

### v1.48.0 → v1.49.0 | Score: 0 | NONE
### v1.49.0 → v1.50.0 | Score: 0 | NONE
### v1.50.0 → v1.50.1 (PATCH) | Score: 0 | NONE

---

### v1.50.1 → v1.51.0 | Score: 3 | MODERATE
**Real breaks:**
- `balancer.SubConn.GetOrBuildProducer`: method added to interface

**Notes:** Adding a method to an interface without an unexported guard method breaks all external implementations. `SubConn` is implemented by custom balancer test doubles.

---

### v1.51.0 → v1.52.0 | Score: 2 | LOW
**Real breaks:**
- `balancer/grpclb/state`: package removed
- `benchmark/stats.MaxFeatureIndex`: constant value changed (12→16)
- `reflection/grpc_reflection_v1alpha` proto file descriptor removed

**Notes:** The `grpclb/state` package was reorganized. The proto descriptor removal could affect reflection users.

---

### v1.52.0 → v1.52.1 (PATCH) | Score: 3 | MODERATE
**Real breaks:**
- `balancer/grpclb/grpclbstate`: package removed

**Notes:** A package was renamed in a **patch** release. Anyone importing `grpclbstate` had a hard compile break with no workaround except changing their import path. This is particularly bad form.

---

### v1.52.1 → v1.52.3 (PATCH) | Score: 0 | NONE

---

### v1.52.3 → v1.53.0 | Score: 3 | MODERATE
**Real breaks:**
- `resolver.Target.Endpoint`: field removed
- `xds.GRPCServer`: lost comparability
- `xds/csds.ClientStatusDiscoveryServer`: lost comparability

**Notes:** `resolver.Target.Endpoint` was replaced by `Target.Endpoint()` method. This breaks every custom resolver that reads the `Endpoint` field directly.

---

### v1.53.0 → v1.54.0 | Score: 0 | NONE
### v1.54.0 → v1.54.1 (PATCH) | Score: 0 | NONE

---

### v1.54.1 → v1.55.0 | Score: 1 | TRIVIAL
**Real breaks:**
- `test/grpc_testing`: package removed

**Notes:** Internal test proto package. No practical impact.

---

### v1.55.0 → v1.55.1 (PATCH) | Score: 0 | NONE

---

### v1.55.1 → v1.56.0 | Score: 4 | HIGH
**Real breaks (10):**
- `balancer.PickResult.Metatada`: field removed (was a typo, renamed to `Metadata`)
- `balancer/weightedroundrobin.Name`: constant value changed
- `interop.NewTestServer`: signature changed
- `interop/grpc_testing.SimpleRequest.OrcaOobReport`: field removed
- `orca.CallMetricRecorder`: removed
- `orca.CallMetricRecorderFromContext`: removed
- `orca.CallMetricsServerOption`: signature changed
- `orca.ErrLoadReportMissing`: removed
- `orca.Register`: signature changed to return `error` not `(*Service, error)`
- `orca.ToLoadReport`: removed

**Notes:** The ORCA (load reporting) API was substantially rewritten. `CallMetricRecorder` and `CallMetricRecorderFromContext` were the primary API for recording custom metrics — their removal breaks every ORCA user. The `PickResult.Metatada` typo fix is amusing but also technically breaking.

---

### v1.56.0 → v1.56.1 (PATCH) | Score: 0 | NONE
### v1.56.1 → v1.56.2 (PATCH) | Score: 0 | NONE
### v1.56.2 → v1.56.3 (PATCH) | Score: 0 | NONE

---

### v1.56.3 → v1.57.0 | Score: 3 | MODERATE
**Real breaks:**
- `balancer/weightedroundrobin.Name`: constant value changed back to original
- `benchmark/stats.MaxFeatureIndex`: value changed (16→18)
- `resolver.Target.Authority`: field removed
- `resolver.Target.Scheme`: field removed

**Notes:** `resolver.Target.Authority` and `.Scheme` removal forces migration to the `url.URL` methods. The weighted round robin name flip-flop (changed in v1.56.0, changed back in v1.57.0) suggests the experimental flag was rushed.

---

### v1.57.0 → v1.57.1 (PATCH) | Score: 0 | NONE
### v1.57.1 → v1.57.2 (PATCH) | Score: 0 | NONE

---

### v1.57.2 → v1.58.0 | Score: 4 | HIGH
**Real breaks (11):**
- `balancer.NewSubConnOptions`: lost comparability
- `balancer.SubConn.Shutdown`: method added to interface
- `benchmark/stats.MaxFeatureIndex`: value changed (18→19)
- `interop.DoSoakTest`: signature changed again
- `interop/grpc_testing.XdsUpdateHealthServiceClient.SendHookRequest`: added to interface
- `resolver.Address.Type`: removed
- `resolver.AddressType` type: removed
- `resolver.Backend` constant: removed
- `resolver.GRPCLB` constant: removed
- `resolver.UnregisterForTesting`: removed
- `xds.NewGRPCServer`: now returns `(*GRPCServer, error)` instead of `*GRPCServer`

**Notes:** Multiple core API breaks in one release. `SubConn.Shutdown` being added to an interface breaks all test doubles. `resolver.Address.Type` removal breaks custom resolvers. `xds.NewGRPCServer` returning an error is a common pattern change but still breaks callers.

---

### v1.58.0 → v1.58.1 (PATCH) | Score: 0 | NONE
### v1.58.1 → v1.58.2 (PATCH) | Score: 0 | NONE
### v1.58.2 → v1.58.3 (PATCH) | Score: 0 | NONE

---

### v1.58.3 → v1.59.0 | Score: 2 | LOW
**Real breaks (11):**
- `interop/grpc_testing.HookRequestCommand*`: enum and related constants removed
- `interop/grpc_testing.HookServiceClient`: new methods added
- `interop/grpc_testing.LoadBalancerStatsResponse_Initial`: removed
- `interop/grpc_testing.LoadBalancerStatsResponse_Trailing`: removed
- `tap.Info`: lost comparability

**Notes:** Mostly interop/generated proto changes. The `tap.Info` comparability loss is the one real-world concern — `tap` interceptors are used in production.

---

### v1.59.0 → v1.60.0 | Score: 4 | HIGH
**Real breaks:**
- `grpc.WithServiceConfig`: removed (core dial option)
- `resolver.ClientConn.NewServiceConfig`: removed from interface
- `stress/client`: package removed
- `stress/grpc_testing`: package removed
- `stress/metrics_client`: package removed

**Notes:** `WithServiceConfig` was the original way to configure service configs. Its removal forces migration to resolver-based service config. This is a core API deletion.

---

### v1.60.0 → v1.60.1 (PATCH) | Score: 0 | NONE

---

### v1.60.1 → v1.61.0 | Score: 3 | MODERATE
**Real breaks:**
- `metadata.FromOutgoingContextRaw`: removed
- `xds/bootstrap.Credentials.Build`: signature changed (added cleanup func return)

**Notes:** `metadata.FromOutgoingContextRaw` was an optimization API added in v1.49.0 and removed here — a 12-version lifespan. The bootstrap credentials change affects xDS deployments.

---

### v1.61.0 → v1.61.1 (PATCH) | Score: 0 | NONE
### v1.61.1 → v1.61.2 (PATCH) | Score: 0 | NONE

---

### v1.61.2 → v1.62.0 | Score: 2 | LOW (but high volume)
**Real breaks (26):**
- All 26 functions in `interop` package had `context.Context` prepended to parameter lists

**Notes:** While 26 breaks sounds bad, they're all in the `interop` package which is testing infrastructure. The pattern (adding `context.Context` as first param) is good API design, but doing it to 26 functions at once in a minor release is aggressive.

---

### v1.62.0 → v1.62.1 (PATCH) | Score: 0 | NONE
### v1.62.1 → v1.62.2 (PATCH) | Score: 0 | NONE

---

### v1.62.2 → v1.63.0 | Score: 4 | HIGH
**Real breaks:**
- `grpc.ServiceConfig.LB`: field removed (core type)
- `grpc.WithChannelzParentID`: signature changed again (pointer to value type)
- `balancer.BuildOptions.ChannelzParentID`: field removed entirely

**Notes:** `ServiceConfig.LB` was a commonly-accessed field for inspecting the load balancing policy. Removing it from the **core** `ServiceConfig` type is very disruptive. The channelz ID was changed *again* (changed in v1.46.0, changed again here).

---

### v1.63.0 → v1.63.1 (PATCH) | Score: 0 | NONE
### v1.63.1 → v1.63.2 (PATCH) | Score: 0 | NONE
### v1.63.2 → v1.63.3 (PATCH) | Score: 0 | NONE

---

### v1.63.3 → v1.64.0 | Score: 3 | MODERATE
**Real breaks (65):**
- `credentials.OtherChannelzSecurityValue.Value`: type changed (protoiface → protoreflect)
- `benchmark` function signatures changed
- `interop/grpc_testing`: massive generated code changes (streaming types → generic types)
- `reflection/grpc_testing_not_regenerate`: package removed

**Notes:** The generated code moved to Go generics for streaming types (`BidiStreamingClient[T, U]` etc.). While this is a good modernization, it changed the type signatures of every streaming method. The `credentials.OtherChannelzSecurityValue.Value` type change is a real break for anyone using channelz security inspection.

---

### v1.64.0 → v1.64.1 (PATCH) | Score: 4 | HIGH
**Real breaks:**
- `metadata.MD.String`: method removed

**Notes:** Removing a method from `metadata.MD` — arguably the most commonly used type in grpc-go after `ClientConn` and `Server` — **in a patch release** is extraordinary. Any logging or debugging code that called `.String()` on metadata would break.

---

### v1.64.1 → v1.65.0 | Score: 3 | MODERATE
**Real breaks:**
- `grpc.PickFirstBalancerName`: changed from `const` to `var`
- `interop/xds`: package removed
- `interop/xds/client`: package removed
- `interop/xds/server`: package removed

**Notes:** Changing `PickFirstBalancerName` from const to var is subtle but breaks code using it in const contexts (e.g., const or array expressions). The interop/xds removals are low impact.

---

### v1.65.0 → v1.65.1 (PATCH) | Score: 0 | NONE

---

### v1.65.1 → v1.66.0 | Score: 5 | SEVERE
**Real breaks (30+):**
- `grpc.NewSharedBufferPool`: removed
- `grpc.RecvBufferPool`: removed (interface)
- `grpc.SharedBufferPool`: removed (type)
- `grpc.WithRecvBufferPool`: removed (dial option)
- `experimental.RecvBufferPool`: removed
- `experimental.WithRecvBufferPool`: removed
- `stats.InPayload.Data`: field removed
- `stats.OutPayload.Data`: field removed
- `health/grpc_health_v1.Health_WatchClient`: type changed to generic
- `health/grpc_health_v1.Health_WatchServer`: type changed to generic
- `reflection/grpc_reflection_v1` and `v1alpha`: streaming types changed to generics
- `balancer/grpclb/grpc_lb_v1`: streaming types changed to generics

**Notes:** The `RecvBufferPool` API was introduced in v1.60.0 and removed just 6 minor versions later. This is a particularly egregious case: an API was promoted from experimental to stable and then deleted. The `stats.InPayload.Data` and `stats.OutPayload.Data` removals are **extremely** impactful — these fields are used by virtually every stats handler implementation for intercepting request/response payloads.

---

### v1.66.0 → v1.66.1 (PATCH) | Score: 0 | NONE
### v1.66.1 → v1.66.2 (PATCH) | Score: 0 | NONE
### v1.66.2 → v1.66.3 (PATCH) | Score: 0 | NONE
### v1.66.3 → v1.67.0 | Score: 0 | NONE
### v1.67.0 → v1.67.1 (PATCH) | Score: 0 | NONE
### v1.67.1 → v1.67.2 (PATCH) | Score: 0 | NONE
### v1.67.2 → v1.67.3 (PATCH) | Score: 0 | NONE

---

### v1.67.3 → v1.68.0 | Score: 3 | MODERATE
**Real breaks:**
- `orca.Register`: signature changed from `*grpc.Server` to `grpc.ServiceRegistrar`
- `stats/opentelemetry`: package removed
- `stats/opentelemetry/csm`: package removed

**Notes:** The OpenTelemetry stats packages were split into a separate module. The `orca.Register` signature change is a late `ServiceRegistrar` migration. The otel package removal is significant — it was the official OpenTelemetry integration point.

---

### v1.68.0 → v1.68.1 (PATCH) | Score: 0 | NONE
### v1.68.1 → v1.68.2 (PATCH) | Score: 0 | NONE

---

### v1.68.2 → v1.69.0 | Score: 4 | HIGH
**Real breaks (20+):**
- `balancer.SubConn.RegisterHealthListener`: method added to interface
- `balancer.SubConn.enforceSubConnEmbedding`: unexported method added (seals interface)
- `balancer/endpointsharding.PickFirstConfig`: changed from const to var
- `experimental/stats.DefaultMetrics`: type changed
- `experimental/stats.Metric`: removed
- `experimental/stats.Metrics`: removed
- `experimental/stats.NewMetrics`: removed
- `stats.OutgoingTags`: removed
- `stats.OutgoingTrace`: removed
- `stats.SetIncomingTags`: removed
- `stats.SetIncomingTrace`: removed
- `stats/opentelemetry`: multiple metric constants removed, type changes

**Notes:** Adding an unexported method to `SubConn` interface effectively seals it so only grpc-go can implement it. This retroactively breaks all existing test doubles and mock implementations. The `stats.OutgoingTags`/`OutgoingTrace` removals break OpenCensus interop. The experimental stats API was completely restructured.

---

### v1.69.0 → v1.69.2 (PATCH) | Score: 0 | NONE
### v1.69.2 → v1.69.4 (PATCH) | Score: 0 | NONE
### v1.69.4 → v1.70.0 | Score: 0 | NONE

---

### v1.70.0 → v1.71.0 | Score: 4 | HIGH
**Real breaks:**
- `balancer.BuildOptions.MetricsRecorder`: field removed
- `balancer.ClientConn.MetricsRecorder`: method added to interface
- `balancer.ClientConn.enforceClientConnEmbedding`: unexported method added (seals interface)
- `balancer/endpointsharding.NewBalancer`: signature completely changed
- `balancer/endpointsharding.ParseConfig`: removed
- `balancer/endpointsharding.PickFirstConfig`: removed
- `interop.DoSoakTest`: signature changed again (to config struct)

**Notes:** Another interface sealing via unexported method addition. `ClientConn` is now sealed, breaking all existing mocks and test implementations. `endpointsharding` was redesigned. The `DoSoakTest` API changed for the *fourth* time.

---

### v1.71.0 → v1.71.1 (PATCH) | Score: 0 | NONE
### v1.71.1 → v1.71.2 (PATCH) | Score: 0 | NONE
### v1.71.2 → v1.71.3 (PATCH) | Score: 0 | NONE

---

### v1.71.3 → v1.72.0 | Score: 4 | HIGH
**Real breaks:**
- `balancer/weightedroundrobin.AddrInfo`: type removed
- `balancer/weightedroundrobin.GetAddrInfo`: removed
- `balancer/weightedroundrobin.SetAddrInfo`: removed
- `balancer/weightedroundrobin.SetAddrInfoInEndpoint`: removed
- `balancer/weightedroundrobin.AddrInfoFromEndpoint`: removed
- `health/grpc_health_v1.HealthClient.List`: method added to interface
- `health/grpc_health_v1.HealthServer.List`: method added to interface
- `resolver.AddressMap`: changed to generic `AddressMapV2[any]`
- `resolver.EndpointMap`: changed to generic `EndpointMap[T any]`
- `resolver/manual.Resolver.CC`: field removed

**Notes:** Adding `.List` to the health service interfaces breaks every custom health server implementation. The `resolver.AddressMap/EndpointMap` generic migration changes the public API of types heavily used by custom balancers. The weightedroundrobin cleanup removes the entire address info API.

---

### v1.72.0 → v1.72.1 (PATCH) | Score: 0 | NONE
### v1.72.1 → v1.72.2 (PATCH) | Score: 0 | NONE
### v1.72.2 → v1.72.3 (PATCH) | Score: 0 | NONE

---

### v1.72.3 → v1.73.0 | Score: 0 | NONE
**Real breaks:** None (Version constant only)

---

### v1.73.0 → v1.73.1 (PATCH) | Score: 0 | NONE

---

### v1.73.1 → v1.74.0 | Score: 4 | HIGH
**Real breaks:**
- `balancer.Balancer.ExitIdle`: method added to interface
- `balancer/endpointsharding.ChildState.Balancer`: type changed
- `balancer/pickfirst/pickfirstleaf.IsManagedByPickfirst`: removed
- `mem.Reader.Reset`: method added to interface

**Notes:** Adding `ExitIdle` to `balancer.Balancer` breaks every custom balancer implementation. This is arguably the most commonly-implemented interface in the grpc-go extension API. `mem.Reader.Reset` breaks custom memory implementations.

---

### v1.74.0 → v1.74.1 (PATCH) | Score: 0 | NONE
### v1.74.1 → v1.74.2 (PATCH) | Score: 0 | NONE
### v1.74.2 → v1.74.3 (PATCH) | Score: 0 | NONE
### v1.74.3 → v1.75.0 | Score: 0 | NONE
### v1.75.0 → v1.75.1 (PATCH) | Score: 0 | NONE

---

### v1.75.1 → v1.76.0 | Score: 2 | LOW
**Real breaks:**
- `xds.ClientPoolForTesting`: internal type path changed

**Notes:** Only affects xDS testing internals.

---

### v1.76.0 → v1.77.0 | Score: 4 | HIGH
**Real breaks:**
- `balancer/pickfirst.ShuffleAddressListForTesting`: removed
- `balancer/pickfirst.Shuffler`: removed
- `balancer/pickfirst/pickfirstleaf.Name`: changed from var to const
- `experimental/stats.MetricsRecorder.RecordInt64UpDownCount`: method added to interface
- `mem.BufferSlice.Reader`: return type changed from `Reader` to `*Reader`
- `mem.Reader`: changed from interface to struct
- `xds/bootstrap.Credentials`: removed
- `xds/bootstrap.GetCredentials`: removed
- `xds/bootstrap.RegisterCredentials`: removed

**Notes:** `mem.Reader` changing from interface to struct is a fundamental type change. The `xds/bootstrap` credential API was removed entirely. Adding a method to `MetricsRecorder` interface breaks all custom metrics implementations.

---

### v1.77.0 → v1.78.0 | Score: 0 | NONE

---

### v1.78.0 → v1.79.0 | Score: 3 | MODERATE
**Real breaks:**
- `experimental/stats.MetricsRecorder.RegisterAsyncReporter`: method added to interface
- `experimental/stats.MetricsRecorder.enforceMetricsRecorderEmbedding`: unexported method added (seals interface)

**Notes:** Another interface sealing. `MetricsRecorder` is now sealed via an unexported method, breaking all custom implementations. This is the third interface sealed in the v1.69–v1.79 era (`SubConn`, `ClientConn`, `MetricsRecorder`).

---

### v1.79.0 → v1.79.1 (PATCH) | Score: 0 | NONE

---

### v1.79.1 → v1.79.2 (PATCH) | Score: 0 | NONE

---

### v1.79.2 → v1.79.3 (PATCH) | Score: 0 | NONE

---

### v1.79.3 → v1.80.0 | Score: 0 | NONE
**Compatible additions only:** `channelz` struct fields (`ChannelData.MaxConnectionsPerSubchannel`, `SocketData.PeerMaxConcurrentStreams`, `SocketData.ReceivedGoawayError`), `mem.NewBinaryTieredBufferPool`, `resolver.EndpointMap.All`, `resolver.AddressMapV2.All`.

**Note:** While this release contains no `gorelease`-detectable API breaks, the behavioral changes from v1.77.0's mandatory new `pick_first` (Happy Eyeballs with IPv6-first address interleaving) continued to cause downstream impact through v1.80.0. See [Case Study §17](#17-case-study-pick-first-happy-eyeballs).

---

## Score Distribution

| Score | Count | % | Description |
|-------|-------|---|-------------|
| 0 | 72 | 51% | No real break (Version constant only) |
| 1 | 3 | 2% | Trivial (test/example packages only) |
| 2 | 8 | 6% | Low (obscure/deprecated/proto internals) |
| 3 | 21 | 15% | Moderate (important subpackages) |
| 4 | 12 | 8% | High (core packages, widely-used interfaces) |
| 5 | 2 | 1% | Severe (mass core API deletion) |

**Releases with score ≥ 3 (real, harmful breaks): 35 out of 142 (25%)**
**Releases with score ≥ 4 (high/severe): 14 out of 142 (10%)**

## Most Harmful Releases (Score 4-5)

| Release | Score | Key Damage |
|---------|-------|------------|
| v1.29.1→v1.30.0 | 5 | Mass deletion: `grpc.Balancer`, `RoundRobin`, `WithBalancer`, `Picker.Pick` rewrite |
| v1.65.1→v1.66.0 | 5 | `RecvBufferPool` deleted, `stats.InPayload.Data`/`OutPayload.Data` removed, generic streaming migration |
| v1.31.1→v1.32.0 | 4 | `RegisterXxxServer` signature change across all services |
| v1.33.3→v1.34.0 | 4 | Second wave of `RegisterXxxServer`, `MethodConfig` internalized, credentials cleanup |
| v1.45.0→v1.46.0 | 4 | `WithBalancerName` removed, channelz ID type changed |
| v1.55.1→v1.56.0 | 4 | ORCA API rewritten (`CallMetricRecorder` removed) |
| v1.57.2→v1.58.0 | 4 | `SubConn.Shutdown` added to interface, `Address.Type` removed |
| v1.59.0→v1.60.0 | 4 | `WithServiceConfig` removed |
| v1.62.2→v1.63.0 | 4 | `ServiceConfig.LB` removed, channelz ID changed again |
| v1.64.0→v1.64.1 | 4 | **PATCH**: `metadata.MD.String` removed |
| v1.68.2→v1.69.0 | 4 | `SubConn` interface sealed, OpenCensus stats removed |
| v1.70.0→v1.71.0 | 4 | `ClientConn` interface sealed, `endpointsharding` redesigned |
| v1.71.3→v1.72.0 | 4 | Health interface expanded, resolver maps genericized |
| v1.73.1→v1.74.0 | 4 | `Balancer.ExitIdle` added to interface, `mem.Reader.Reset` added |
| v1.76.0→v1.77.0 | 4 | `mem.Reader` interface→struct, xds bootstrap credentials removed |

## Patch Releases with Real Breaks

| Release | Score | What Broke |
|---------|-------|------------|
| v1.20.0→v1.20.1 | 1 | xDS balancer internal change |
| v1.33.1→v1.33.2 | 2 | 458 protobuf XXX_ changes |
| v1.52.0→v1.52.1 | 3 | `grpclbstate` package removed |
| v1.64.0→v1.64.1 | 4 | `metadata.MD.String` removed |

---

## Patterns and Observations

### Interface Method Addition as a Weapon
grpc-go repeatedly adds methods to exported interfaces, breaking all external
implementations. This happened to:
- `balancer.SubConn` (v1.51.0, v1.58.0, v1.69.0)
- `balancer.ClientConn` (v1.36.1→v1.37.0, v1.71.0)
- `balancer.Balancer` (v1.74.0)
- `resolver.ClientConn` (v1.23.1→v1.24.0)
- `health/grpc_health_v1.HealthServer` (v1.72.0)
- `experimental/stats.MetricsRecorder` (v1.77.0, v1.79.0)
- `mem.Reader` (v1.74.0, then converted to struct in v1.77.0)

### Interface Sealing (Unexported Methods)
Starting in v1.69.0, grpc-go began adding unexported methods to interfaces to
prevent external implementation:
- `SubConn.enforceSubConnEmbedding` (v1.69.0)
- `ClientConn.enforceClientConnEmbedding` (v1.71.0)
- `MetricsRecorder.enforceMetricsRecorderEmbedding` (v1.79.0)

This retroactively broke all existing test doubles. The Go way to do this is to
have the unexported method from the start.

### Repeated API Churn on Same Surfaces
Some APIs were changed multiple times:
- `interop.DoSoakTest`: changed in v1.48.0, v1.58.0, v1.62.0, v1.71.0 (4 times)
- `WithChannelzParentID`: changed in v1.46.0 and v1.63.0
- `balancer/weightedroundrobin.Name`: changed in v1.56.0 and v1.57.0
- `stats/opentelemetry`: added v1.66(?), removed v1.68.0, readded differently
- `RecvBufferPool`: added experimental, promoted, then entirely removed in v1.66.0

### The "Experimental" Trap
APIs introduced as "experimental" were later promoted and then broken or removed:
- `RecvBufferPool` (promoted then deleted)
- `experimental/stats.Metrics` (removed in v1.69.0)
- `experimental.WithRecvBufferPool` (removed)

### Behavioral Breaks Without API Changes
Some of the most impactful changes don't appear in `gorelease` output at all:
- `pick_first` Happy Eyeballs (v1.77.0): IPv6-first address interleaving broke
  IPv4-only environments with 250ms+ latency penalties or connection failures
- `Dial` → `NewClient` default resolver change: `passthrough` → `dns` changed
  connection behavior for every gRPC client
- `localhost` resolution (v1.65.0+): `grpc.NewClient("localhost:50051")` fails
  when server only listens on IPv4 (grpc-go#7429, 33 comments)

---

## Real-World GitHub Issues: Evidence of Community Impact

The following issues were filed by actual users who experienced breakage from
grpc-go's breaking changes. They are organized by the breaking change category
they relate to.

### 1. "Update your SemVer Policy Please" — [#3798](https://github.com/grpc/grpc-go/issues/3798)

**Filed by:** sethgrid (Twilio SendGrid)
**Version:** Attempted upgrade from v1.21.1 → v1.30.0
**What broke:** `WithWaitForHandshake` removal broke their MTA (mail transfer agent) build at Twilio SendGrid.
**Quote:** *"I apologize if this sounds salty - but it is because I am. I was working an incident over night and this issue made my life harder."*
**Quote:** *"You don't get to claim to 'use semver' but ignore parts you don't like."*
**Response:** dfawley closed the issue immediately, saying the function was "clearly documented as experimental." The user pointed out the docstring says "Deprecated" not "Experimental."
**Impact:** A major email infrastructure company's build pipeline was broken during an active incident.

### 2. "Breaking change in non-major release" — [#3726](https://github.com/grpc/grpc-go/issues/3726)

**Filed by:** gbbr (Datadog)
**Version:** `naming` package removed
**What broke:** The `naming` package removal broke `google.golang.org/api`, making it impossible to use the latest grpc release alongside Google's own API package.
**Quote:** *"A deprecated package means that it will be removed in the next major version, which means v2.0.0... With this change you have technically broken semver."*
**Response:** dfawley closed immediately: "Please see our published versioning policy. The package was clearly marked as experimental at GA."
**Linked PR:** [DataDog/dd-trace-go#688](https://github.com/DataDog/dd-trace-go/pull/688) — Datadog had to pin grpc@v1.28.0.

### 3. `naming` package removal ripple effects — [#5072](https://github.com/grpc/grpc-go/issues/5072)

**Filed by:** ayanmw
**Version:** v1.43.0
**What broke:** `go mod tidy` fails because etcd (via viper, via crypt) imports the deleted `naming` package.
**Quote:** *"IT IS VERY VERY VERY VERY VERY CONFUSE ME!!!!!!!!!!!!"*
**Impact:** Users couldn't add unrelated dependencies (like a Redis client) because the grpc-go version conflict with etcd was unsolvable within the module system.

### 4. `encoding.GetCodec(proto.Name)` broke in v1.66.0 — [#7569](https://github.com/grpc/grpc-go/issues/7569)

**Filed by:** ash2k
**Version:** v1.66.0
**What broke:** `encoding.GetCodec(proto.Name)` returns nil after the CodecV2 migration.
**Affected projects:** ~50 open source projects including **Pulumi**. A Sourcegraph search showed 700+ usages (though many were vendored).
**Quote (redloaf):** *"Please consider reopening this and addressing the breakage. The users who were calling it with proto seem to be numerous and high-profile: kubernetes, loki, docker, pulumi, kaniko, kops, k6, podman, nginx."*
**Response:** dfawley: *"Users are not meant to access the registry... so probably the biggest mistake was not putting the GetCodec function in an internal package."*

### 5. `stats.InPayload.Data` removal — [#7794](https://github.com/grpc/grpc-go/issues/7794)

**Filed by:** mohdjishin
**Version:** v1.66.0
**What broke:** Raw serialized data access via `stats.InPayload.Data` was removed. The user's digital signature verification system depended on accessing exact bytes for authenticity checking.
**Quote:** *"The removal of payload.Data does impact applications like digital signature verification... we sign the serialized raw data, and upon receiving it, we verify the signature against the exact bytes."*
**Response:** dfawley acknowledged the breakage ("Apologies for the breakage!") but said it was intentional for performance reasons. The suggested workaround was a 4-step custom codec + handler registration hack that dfawley himself described as *"a lot of hoops to jump through."*
**Outcome:** Issue closed as "we don't plan to pursue this."

### 6. `status.Details` implicit V1→V2 breakage — [#7679](https://github.com/grpc/grpc-go/issues/7679)

**Filed by:** Einsfier (povsister)
**Version:** v1.62.0
**What broke:** `status.Details()` silently changed return type from `proto.MessageV1` to `proto.MessageV2`, breaking type assertions in gRPC error detail handling code.
**Quote:** *"Our gRPC clients can not properly retrieve the customized err detail message from gRPC status."*
**Impact:** Any organization using protobuf V1-generated code with gRPC status details had their error handling silently break. The issue was acknowledged as a genuine backward incompatibility.

### 7. v1.64.0→v1.68.1 ALPN enforcement broke AWS deployments — [#7922](https://github.com/grpc/grpc-go/issues/7922)

**Filed by:** AnomalRoil
**Version:** v1.67.0 (discovered upgrading to v1.68.1)
**What broke:** ALPN enforcement in TLS connections broke deployments behind AWS Classic Load Balancers and NGINX stream proxies.
**Quote:** *"We routinely updated our dependencies and released a new patch version without thinking too much about it since it built locally, passed integration tests, built in Github actions and all... We deployed it in our test AWS environment and it is now somewhat broken."*
**Comment from stanhu:** *"I've been working with a customer that ran into downtime due to this change."* NGINX stream module doesn't send ALPN, breaking the connection.
**Impact:** Production downtime for multiple organizations. Required emergency workaround via environment variable.

### 8. `protoc-gen-go-grpc` forward compatibility requirement — [#3669](https://github.com/grpc/grpc-go/issues/3669) (86 comments)

**Filed by:** belak; extensive pushback from bufdev (Buf), neild, and many others
**What broke:** The new `protoc-gen-go-grpc` required embedding `UnimplementedXxxServer`, breaking every existing gRPC server implementation.
**Quote (bufdev, creator of Buf):** *"This change will further erode trust in the Protobuf/gRPC community and have the opposite effect of its intent."*
**Quote (bufdev):** *"The issue is that grpc-go as a whole IS 1.0, and has been for a while. More to the point, in practice, this generator is a port from another 1.0'ed repository, where people are being asked to move to this."*
**Quote (g00nix):** *"I would really need to know when the version with false as a default will be stable, as now I have to explain to a lot of people new to coding why compiler errors are better than runtime errors, as they are all giving the argument 'but gRPC now prefers runtime errors so they must be better'."*
**Impact:** This may be the most broadly impactful single change in grpc-go history, forcing every Go gRPC server in existence to embed a struct or set a codegen flag.

### 9. xDS v1.66.0 regression — [#7592](https://github.com/grpc/grpc-go/issues/7592)

**Filed by:** howardjohn (Istio)
**Version:** v1.66.0
**What broke:** `xds.BootstrapContentsForTesting` regressed.
**Impact:** Affected Istio (the most popular service mesh).

### 10. v1.31.0 broke CircleCI build — [#3782](https://github.com/grpc/grpc-go/issues/3782)

**Filed by:** amaraliou
**Version:** v1.31.0
**What broke:** Build failure in CI due to breaking API changes.

### 11. Metadata backward compatibility break — [#1178](https://github.com/grpc/grpc-go/issues/1178)

**Filed by:** tsuna
**Version:** ~v1.3.0 (pre go.mod)
**What broke:** `metadata.FromContext(metadata.NewContext(ctx, md))` stopped returning the metadata after the incoming/outgoing split.
**Ripple effects:** Triggered issues in grpc-gateway ([#358](https://github.com/grpc-ecosystem/grpc-gateway/issues/358)), go-grpc-middleware ([#38](https://github.com/grpc-ecosystem/go-grpc-middleware/pull/38)), Helm ([#2355](https://github.com/helm/helm/issues/2355)), and Datadog ([#120](https://github.com/DataDog/dd-trace-go/issues/120)).

### 12. `balancer`/`resolver` experimental API changes notice — [#6472](https://github.com/grpc/grpc-go/issues/6472) (pinned, open)

**Filed by:** dfawley (grpc-go maintainer)
**Purpose:** Pre-announcement of upcoming breaking changes to the balancer and resolver APIs.
**Key detail:** The label `Type: API Change` is described as *"Breaking API changes (experimental APIs only!)"* — the maintainers acknowledge these are breaking changes but justify them via the "experimental" designation.
**Linked issues:** etcd ([#15145](https://github.com/etcd-io/etcd/issues/15145)) had to work to remove dependency on grpc-go's "experimental" API. Bazel remote-apis-sdks ([#499](https://github.com/bazelbuild/remote-apis-sdks/issues/499)) was also affected.

---

## Summary Assessment

### The Core Problem

grpc-go claims semver compliance via v1.x.y versioning but ships breaking changes in
minor (and occasionally patch) releases. They justify this through a custom
[versioning policy](https://github.com/grpc/grpc-go/blob/master/Documentation/versioning.md)
that reserves the right to remove "experimental" APIs in any release. However:

1. **There is no `experimental` concept in Go's type system.** Go modules and the
   Go 1 compatibility promise set community expectations that`v1.x.y` follows semver.
   grpc-go's custom policy violates that shared understanding.

2. **The "experimental" label is applied retroactively and broadly.** Major API
   surfaces used by thousands of projects (`encoding`, `balancer`, `resolver`,
   `stats`) are labeled "experimental" years after introduction.

3. **Core, non-experimental APIs are also broken.** `metadata.MD.String` (v1.64.1
   patch), `grpc.WithServiceConfig` (v1.60.0), `grpc.ServiceConfig.LB` (v1.63.0),
   `grpc.WithBalancerName` (v1.46.0), `stats.InPayload.Data` (v1.66.0) — none of
   these were "experimental."

4. **The Go module system amplifies the damage.** When grpc-go breaks API, it
   doesn't just affect direct users — it cascades through the dependency graph.
   The `naming` package removal made it impossible to use some etcd+grpc
   combinations. The codec breakage affected Kubernetes, Docker, and Pulumi.

### By the Numbers (v1.15.0 → v1.80.0)

- **142 consecutive release pairs** analyzed
- **35 releases** (25%) contained real, harmful API breaks (score ≥ 3)
- **14 releases** (10%) contained high or severe breaks (score ≥ 4)
- **4 patch releases** shipped real breaking changes
- **0 major version bumps** despite hundreds of incompatible API changes

---

# Part III: Cross-Ecosystem Resources


Resources from other language ecosystems dealing with the same core problems
as stablerpc-go: maintaining API/ABI compatibility, honest semver, safe
evolution of library interfaces, diamond dependencies, and the "transmission
vector" problem.

---

## Foundational Concepts

### Hyrum's Law
- **URL**: https://www.hyrumslaw.com/
- **Key insight**: "With a sufficient number of users of an API, it does not
  matter what you promise in the contract: all observable behaviors of your
  system will be depended on by somebody."
- **Relevance**: Explains why grpc-go's "internal" or "undocumented" APIs still
  break downstream users. The implicit interface eventually matches the
  implementation, no matter what the docs say.

### Rich Hickey — "Spec-ulation" (Talk, 2016)
- **URL**: https://www.youtube.com/watch?v=oyLBGkS5ICk
- **Key insight**: Breaking changes are a failure of design. A truly compatible
  evolution means *accretion* (only adding), never *breakage* (removing or
  changing). Renaming a thing that changed is more honest than redefining an
  existing name. "Versioning" as practiced is just "name-breaking."
- **Relevance**: The philosophical foundation for why stablerpc-go refuses to
  ship removals and renames behind the same v1.x import path. Hickey's
  prescription—grow, don't break—maps directly to the multi-module split
  approach.

### Google SWE Book, Chapter 21 — "Dependency Management" (Titus Winters)
- **URL**: https://abseil.io/resources/swe-book/html/ch21.html
- **Key insight**: Comprehensive treatment of diamond dependencies, SemVer's
  limitations (overconstrain and overpromise), "Live at Head" as an
  alternative, and compatibility promises across ecosystems (C++, Go, Abseil,
  Boost). SemVer is a "lossy-compression shorthand estimate" built on human
  judgment, not proof. MVS helps but doesn't fix the fundamentals.
- **Relevance**: The canonical industry reference for everything stablerpc-go
  is trying to solve. Explicitly discusses the Go module system, the diamond
  dependency problem, and how monolithic modules amplify SemVer's
  overconstrain problem ("SemVer Might Overconstrain" section).

---

## Rust

### dtolnay/semver-trick
- **URL**: https://github.com/dtolnay/semver-trick
- **Key insight**: When releasing a major version bump, the *old* version can
  re-export types from the *new* version, making both versions interoperable
  and avoiding a coordinated ecosystem-wide upgrade ("libcpocalypse"). Types
  from v1 become transparent wrappers around v2 types.
- **Limitations**: Doesn't help with sealed trait method additions, MSRV bumps,
  or removing items from the old version.
- **Relevance**: Directly analogous to what stablerpc-go's "Migration Promise"
  achieves: old import paths continue to work by delegating to new structures.

### RFC 1105 — API Evolution Guidelines
- **URL**: https://rust-lang.github.io/rfcs/1105-api-evolution.html
- **Key insight**: Comprehensive classification of which changes are "major"
  (breaking) vs "minor" (non-breaking) for Rust APIs. Key principle: "minor
  changes should require at most minor amounts of work upon upgrade" and
  "not all breaking changes are major." Covers structs (adding private fields),
  enums (adding variants = major), traits (adding non-defaulted items = major,
  adding defaulted items = minor), and trait implementations.
- **Mitigation strategies**: Crater tool (test changes against entire crates.io
  ecosystem), elaborate source (resolve all dispatch to UFCS), sealed traits,
  `#[non_exhaustive]` enums.
- **Relevance**: The most thorough specification of what "API compatible" means
  for a language with traits/interfaces. The sealed traits concept maps
  directly to Go's sealed interfaces in the stablerpc-go design.

### Cargo SemVer Compatibility Reference
- **URL**: https://doc.rust-lang.org/cargo/reference/semver.html
- **Key insight**: Exhaustive, machine-readable categorization of
  major/minor/possibly-breaking changes organized by language feature (items,
  types, structs, enums, traits, generics, functions, attributes, cargo
  features). Includes concrete before/after code examples.
- **Relevance**: The most detailed reference for classifying API changes by
  severity. A model for how gorelease/apidiff could be documented.

### Rust API Guidelines — C-STABLE
- **URL**: https://rust-lang.github.io/api-guidelines/necessities.html#public-dependencies-of-a-stable-crate-are-stable-c-stable
- **Key insight**: "Public dependencies of a stable crate are stable." A crate
  cannot honestly be stable (≥1.0.0) if its public API re-exports types from
  an unstable (0.x) dependency.
- **Relevance**: Directly relevant to grpc-go's problem—it claims v1.x
  stability while exposing experimental, constantly-changing APIs. Also
  relevant to OTel's dependency on grpc-go: you can't be stable if your deps
  aren't.

---

## Go

### Go 1 Compatibility Promise
- **URL**: https://go.dev/doc/go1compat
- **Key insight**: "Programs written to the Go 1 specification will continue to
  compile and run correctly, unchanged, over the lifetime of that
  specification. The APIs may grow, acquiring new packages and features, but
  not in a way that breaks existing Go 1 code." Explicit carve-outs for
  security, bugs, unspecified behavior, struct literals, and unsafe.
- **Relevance**: The standard that grpc-go's v1.x *should* be meeting but
  isn't. The Go 1 compat promise is the social contract that Go's module
  system and MVS are built on.

### Russ Cox — "Semantic Import Versioning" (vgo blog series, Part 3)
- **URL**: https://research.swtch.com/vgo-import
- **Key insight**: The Import Compatibility Rule: "If an old package and a new
  package have the same import path, the new package must be backwards
  compatible with the old package." Incompatible changes require a new import
  path (major version in path). The OAuth2/Moauth/Azure/AWS story demonstrates
  exactly how diamond dependencies form and why semantic import versioning
  (putting v2 in the import path) resolves them structurally.
- **Key quote**: "Dependency hell is really just mutability hell writ large."
- **Relevance**: This is the theoretical foundation for Go modules. grpc-go
  violates the import compatibility rule with every breaking release.
  stablerpc-go restores it by splitting experimental APIs into v0.x modules.

### Russ Cox — "Minimum Version Selection"
- **URL**: https://research.swtch.com/vgo-mvs
- **Key insight**: MVS assumes that newer versions within a major version are
  always compatible (per semver). It selects the *minimum* version that
  satisfies constraints, producing "high-fidelity builds." This assumption
  breaks catastrophically when dependencies don't actually follow semver.
- **Relevance**: MVS is exactly why grpc-go's semver violations are so
  damaging—the Go toolchain *trusts* that v1.66.1 is compatible with v1.65.0.
  When it isn't, there's no mechanism to express that incompatibility.

---

## Swift

### Swift Library Evolution / ABI Stability
- **URL**: https://www.swift.org/blog/library-evolution/
- **Key insight**: Swift distinguishes between a "resilience boundary" (where
  ABI stability matters, like OS frameworks) and non-resilient code (where
  recompilation is assumed). Specific opt-in annotations control what can
  change:
  - `@frozen` — struct/enum layout is fixed; adding stored properties is a
    breaking change, but access is faster.
  - `@inlinable` — function body is part of the ABI; can't change without
    breaking.
  - Default (resilient) — members can be freely added/removed/reordered.
- **Safe resilient changes**: Add members to non-frozen types, add protocol
  requirements with defaults, insert a new superclass, add conformances.
- **Breaking changes**: Remove ABI-public declarations, add stored properties
  to frozen types, change function signatures.
- **Relevance**: Swift's approach of explicit opt-in to stability (via
  `@frozen`) rather than default stability is the mirror image of
  stablerpc-go's approach: explicitly marking what is stable (Tier 1) vs
  experimental (Tier 2/v0.x).

---

## Haskell

### Package Versioning Policy (PVP)
- **URL**: https://pvp.haskell.org/
- **Key insight**: Haskell uses A.B.C.D versioning where A.B is the "major"
  version. Breaking changes: entity removal, type changes, adding orphan
  instances. Non-breaking: new bindings, new types, new classes. The "leaking
  instances" problem (where a transitive dependency's instance additions can
  break downstream code) is directly analogous to the diamond dependency
  problem.
- **Tools**: `precis`, `check-pvp` for automated compatibility checking.
- **Relevance**: The PVP's treatment of "leaking instances" closely parallels
  the grpc-go transmission vector problem—changes deep in the dependency
  graph affect seemingly unrelated downstream code.

---

## Elm

### Enforced Semantic Versioning
- **URL**: https://github.com/elm/compiler (elm diff, elm bump commands)
- **Key insight**: Elm's package manager *mechanically enforces* semver. The
  compiler computes the API diff between two versions and *tells you* whether
  the change is major, minor, or patch. You cannot publish a package with an
  incorrect version bump. `elm diff` shows exactly what changed.
- **Relevance**: Elm is the gold standard for "the tooling should enforce
  compatibility, not rely on human judgment." This is what gorelease aspires
  to, but Elm makes it mandatory, not advisory. If grpc-go were in the Elm
  ecosystem, it literally could not publish 100% of its releases as minor/patch
  bumps.

---

## Java

### JLS Chapter 13 — Binary Compatibility
- **URL**: https://docs.oracle.com/javase/specs/jls/se17/html/jls-13.html
- **Key insight**: Java's language specification formally defines binary
  compatibility at the class file level. Adding methods/constructors is safe.
  Adding overloads doesn't break pre-existing binaries (resolution is
  compile-time). Changing superclass hierarchy is safe if no members are lost.
  Adding default methods to interfaces is binary-compatible but may cause
  `IncompatibleClassChangeError` at invocation.
- **Relevance**: Java's formal binary compatibility spec shows what it looks
  like when compatibility rules are baked into the language specification
  itself, not left as social convention.

### OSGi Semantic Versioning
- **URL**: https://docs.osgi.org/whitepaper/semantic-versioning/
- **Key insight**: OSGi provides Java bundle versioning with explicit version
  ranges. Distinguishes between "provider" and "consumer" of an API—a provider
  (implementor of an interface) is broken by adding methods, while a consumer
  (caller) is not. Different version bump rules for providers vs consumers of
  the same API.
- **Relevance**: The provider/consumer distinction is exactly the problem with
  Go interfaces: adding a method to an interface breaks all implementors but
  not callers. OSGi's framework for reasoning about this is directly
  applicable.

---

## .NET / C#

### .NET Library Guidance — Breaking Changes
- **URL**: https://learn.microsoft.com/en-us/dotnet/standard/library-guidance/breaking-changes
- **Key insight**: Three categories of breaking changes: source breaking
  (won't compile), binary breaking (won't link), behavior breaking (different
  runtime behavior). "Low and middle-level libraries are most affected" by
  breaking changes. Advice: use abstract base classes instead of interfaces
  (methods can be added to abstract classes, not interfaces, without breaking).
  Consider keeping obsolete APIs indefinitely.
- **Relevance**: The "low and middle-level libraries" observation applies
  perfectly to grpc-go's position in the ecosystem. The advice against
  interfaces in favor of abstract classes is analogous to Go's sealed
  interfaces / functional options patterns.

### .NET Change Rules for Compatibility
- **URL**: https://learn.microsoft.com/en-us/dotnet/core/compatibility/categories
- **Key insight**: Detailed ✔️/❌/❓ classification for every category of type
  and member change. `TypeForwardedToAttribute` allows moving types between
  assemblies without breaking consumers—the runtime follows the forwarding
  transparently.
- **Relevance**: `TypeForwardedTo` is .NET's native equivalent of the
  semver-trick: you can split a monolithic assembly into multiple assemblies
  while keeping the old assembly as a forwarding layer. This is conceptually
  what stablerpc-go does with its module split.

### Default Interface Methods (C# 8.0+)
- **URL**: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/tutorials/default-interface-methods-versions
- **Key insight**: C# 8.0 added default interface methods, allowing new methods
  to be added to interfaces without breaking existing implementors. This is a
  language-level solution to the interface evolution problem.
- **Relevance**: Go doesn't have default interface methods, which is why adding
  methods to interfaces like `grpc.ClientConnInterface` is always a breaking
  change. Understanding this gap helps explain why Go requires different
  strategies (sealed interfaces, separate v0.x modules).

---

## C / C++

### KDE Binary Compatibility Issues With C++
- **URL**: https://community.kde.org/Policies/Binary_Compatibility_Issues_With_C%2B%2B
- **Key insight**: Comprehensive do's and don'ts for C++ ABI compatibility.
  The d-pointer (pimpl) idiom allows adding private members without breaking
  ABI. Cannot: add virtual functions to non-leaf classes, change parameter
  types, remove exported functions. Can: add non-virtual functions, add enum
  values, add static members.
- **Relevance**: The pimpl idiom is the C++ equivalent of Go's unexported
  fields + functional options pattern—it provides an evolution boundary
  between public API and private implementation.

### Qt Version Compatibility
- **URL**: https://doc.qt.io/qt-6/version-compatibility.html
- **Key insight**: Major releases may break binary/source compat. Minor
  releases are backward binary and source compatible. Patch releases are both
  forward and backward compatible. Qt explicitly documents and commits to
  these guarantees.
- **Relevance**: Qt is a real-world example of a large, widely-used C++
  library maintaining strict compatibility guarantees across minor releases—
  the standard that grpc-go should aspire to for its v1.x series.

### Linux Kernel — "Stable API Nonsense"
- **URL**: https://www.kernel.org/doc/Documentation/process/stable-api-nonsense.rst
- **Key insight**: The Linux kernel explicitly does NOT promise a stable
  internal API or ABI. Rationale: stability freezes design mistakes, prevents
  security fixes, and imposes maintenance burden. Solution: keep your driver
  in-tree, and when interfaces change, the person making the change updates all
  callers. The kernel-to-userspace interface (syscalls), however, IS stable.
- **Relevance**: The kernel's approach is the polar opposite of what libraries
  need—but it works because the kernel is a monorepo where all callers are
  visible. grpc-go can't take this approach because its callers are external
  and invisible. The kernel's clear distinction between "internal interface
  (unstable)" and "external interface (stable)" is exactly what stablerpc-go
  creates with Tier 1 (stable) vs Tier 2 (v0.x, unstable).

---

## Abseil (Google C++ Libraries)

### Abseil Compatibility Guidelines
- **URL**: https://abseil.io/about/compatibility
- **Key insight**: Abseil promises a limited form of API compatibility: "we
  won't make a breaking API change without also providing an automated
  refactoring tool that will transform code from the old API to the new
  transparently." No ABI compatibility promised. No indefinite compatibility
  promised. The goal is that the highest cost of any change is "run this tool."
- **Relevance**: Abseil represents a middle ground: stability is promised not
  as frozen APIs but as a commitment to *mitigate* breakage with tooling. This
  is relevant to how stablerpc-go's Tier 2 modules could evolve—with gofix
  or similar automated migration tools.

---

## The Context Mismatch

The C++ and Abseil entries above, together with the kernel's "Stable
API Nonsense" and Google's SWE Book chapter on dependency management,
illuminate the context in which grpc-go's compatibility posture was
formed. gRPC is a Google project, and Google's core infrastructure
libraries—Abseil, Protobuf, gRPC itself—are developed primarily in
C++ within a monorepo where all callers are visible. In that
environment, the practices described by Titus Winters work
beautifully: break what you need to break, fix all callers in the
same commit, rely on CI rather than version numbers, "Live at Head."
Abseil's compatibility promise—"we'll provide a tool"—is viable when
you can run that tool across every caller before the change lands.

These are sound engineering practices. They reflect deep experience
with large-scale software maintenance, and they have produced
excellent infrastructure.

The difficulty arises at the boundary. When the same team publishes
a Go module to the external ecosystem, the context changes in ways
that matter:

- **No monorepo.** Callers are invisible. You cannot fix OTel, etcd,
  or Kubernetes in the same commit. The OTel Collector community
  recognized this gap and added Go workspace ("monorepo") support to
  the builder tool ([#9252](https://github.com/open-telemetry/opentelemetry-collector/issues/9252),
  [#10098](https://github.com/open-telemetry/opentelemetry-collector/pull/10098))
  with a `--skip-new-go-module` flag, so that users in an existing
  Go module environment could use normal `go get` workflows instead
  of having the builder regenerate `go.mod` from scratch on every
  invocation. This was a consumer-side mitigation: it gave users
  control over *when* to take a grpc-go update, but it could not
  make the update itself safe.
- **No "run this tool."** External users have their own release
  schedules, CI pipelines, and deployment constraints. An automated
  refactoring tool helps, but it is not the same as applying the fix
  yourself.
- **Go's MVS trusts version numbers.** Unlike C++ (no package
  manager) or Bazel (pin everything), Go's module system makes a
  structural assumption: v1.66.1 is compatible with v1.65.0. The
  toolchain offers no mechanism to express "this minor release is
  actually incompatible." When that assumption is violated, the
  failure mode is silent breakage at `go get -u` time.
- **The kernel's escape hatch doesn't apply.** The kernel says "get
  your code in-tree." Go modules say the opposite: every consumer
  is out-of-tree by definition.

None of this is a criticism of the engineering culture that produced
these practices. It is an observation that practices optimized for
one context—internal, monorepo, full-visibility—don't transfer
automatically to another—external, distributed, version-mediated.
Russ Cox's body of work on semantic import versioning, MVS, and the
import compatibility rule represents the Go ecosystem's answer to
this context shift. stablerpc-go simply applies that answer, with
the benefit of hindsight, to a codebase whose maintainers have been
operating—understandably—from a different set of assumptions.

---

## Cross-Cutting Themes

| Theme | Ecosystems | Takeaway |
|---|---|---|
| **Stable deps required for stable crate** | Rust (C-STABLE), Go (import compat rule) | You can't honestly be v1.x if your public API includes unstable types |
| **Module/package splitting** | Rust (semver-trick), .NET (TypeForwardedTo), stablerpc-go | Split monoliths; old paths delegate to new structure |
| **Sealed / non-exhaustive types** | Rust (#[non_exhaustive]), Swift (@frozen), Go (sealed interfaces) | Opt-in to stability per declaration, not per module |
| **Interface evolution problem** | Go (no default methods), Java (default methods since Java 8), C# (DIMs since 8.0), Rust (sealed traits) | Adding methods to interfaces breaks implementors; languages solve this differently |
| **Diamond dependency / transmission vector** | Go (MVS), Rust (semver-trick), SWE Book Ch21, Haskell (leaking instances) | The core problem; solution requires either interop between versions or splitting |
| **Tooling enforcement** | Elm (elm diff), Rust (Crater), Go (gorelease/apidiff) | Human judgment alone doesn't scale; tools must verify compatibility claims |
| **Accretion over breakage** | Rich Hickey (Spec-ulation), Go 1 compat, Linux (syscall stability) | Only add, never remove; if you must break, make it a new thing |
| **Hyrum's Law vs. SemVer** | Google SWE Book, Abseil, Hyrum's Law | SemVer is a lossy estimate; any observable behavior will be depended upon |
