# grpc-go v1.x Breaking Changes: Comprehensive Evidence

Corroborating evidence from GitHub issues, downstream projects, official
documentation, and community discussions. This supplements the `gorelease`
quantitative analysis in `FINDINGS.md` and `SCORED_REPORT.md`.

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
17. [ConnectRPC: A Competitor Born from grpc-go's Instability](#17-connectrpc)
18. [Community Voices: Hacker News, Blog Posts](#18-community-voices)
19. [The Maintainer Perspective: Quotes](#19-maintainer-quotes)
20. [Downstream Revert Evidence](#20-downstream-revert-evidence)
21. [Summary of Impact](#21-summary-of-impact)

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

Our `gorelease` analysis of 102 consecutive version pairs (v1.15.0 → v1.79.1)
shows **100% are flagged as incompatible** by Go's own tooling, and **43% contain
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

## 17. ConnectRPC: A Competitor Born from grpc-go's Instability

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

## 18. Community Voices: Hacker News, Blog Posts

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

## 19. The Maintainer Perspective: Quotes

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

## 20. Downstream Revert Evidence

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

---

## 21. Summary of Impact

### By the numbers

- **100%** of grpc-go v1.x release pairs are flagged as incompatible by `gorelease`
- **43%** contain real API breaks beyond the `Version` constant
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
| [etcd#15145](https://github.com/etcd-io/etcd/issues/15145) | Remove dependency on grpc-go's experimental API | 3+ year migration effort, still open |
| [etcd#19700](https://github.com/etcd-io/etcd/issues/19700) | panic: comparing uncomparable type | Runtime panic from grpc-go v1.71.0 |
| [otel-go#5976](https://github.com/open-telemetry/opentelemetry-go/issues/5976) | OTLP GRPC exporters don't respect NO_PROXY | NewClient proxy bug impact |

## Appendix: External Sources

| Source | Type | Significance |
|--------|------|-------------|
| [Connect: A better gRPC](https://buf.build/blog/connect-a-better-grpc) | Blog post (Buf, June 2022) | Competitor cites grpc-go instability as motivation |
| [gRPC: The Ugly Parts](https://kmcd.dev/posts/grpc-the-ugly-parts/) | Blog post (Sept 2024, 111 pts on HN) | Ecosystem critique of grpc-go's design choices |
| [Go vgo: Semantic Versioning and Human Error](https://sdboyer.io/vgo/failure-modes/) | Article (2018) | grpc-go used as primary example of semver violation |
| [HN: sethammons on Curl 8.0.1](https://news.ycombinator.com/item?id=35244488) | HN comment (March 2023) | #3798 filer still complaining about grpc-go years later |
| [HN: Groxx on gRPC Ugly Parts](https://news.ycombinator.com/item?id=41431679) | HN thread (Sept 2024) | "Breaking changes... almost never have a breaking semver change" |
| [grpc-go versioning.md](https://github.com/grpc/grpc-go/blob/master/Documentation/versioning.md) | Official policy | Claims semver 2.0.0 compliance with exceptions |
