# Cross-Ecosystem Resources: API Compatibility, Semver, and Safe Library Evolution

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
