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
43% of all releases contain real API-breaking changes (see
[FINDINGS.md](./FINDINGS.md) for the exhaustive `gorelease` analysis).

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

- **`stablerpc.io/grpc` (v1.x)** — The stable core that the vast
  majority of users depend on. This module's API surface will pass
  `gorelease` checks across every minor release. Period.

- **`stablerpc.io/grpc/resolver` (v0.x)** — The resolver extension
  point. API may change between minors.

- **`stablerpc.io/grpc/balancer` (v0.x)** — The balancer extension
  point. API may change between minors.

- **`stablerpc.io/grpc/stats` (v0.x)** — The stats handler API.

- **Additional v0.x modules** for other experimental subsystems
  (xds, orca, channelz, etc.)

Users who only import the stable core get real semver guarantees.
Users who import experimental modules get honest v0.x signaling and
can pin versions knowingly.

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

### Open Questions for the Oracle

Before finalizing module boundaries, we need answers on several points:

1. **The `grpc` root package itself**: It contains `DialOption`,
   `ServerOption`, `CallOption` types and functional option constructors
   (`WithTransportCredentials`, `WithBlock`, etc.). Some of these
   constructors reference experimental types. Do we treat the root
   package as entirely stable and handle experimental options how?
   Options:
   - (a) Stable root package, experimental options live in their v0.x
     modules and are passed as `grpc.DialOption` via adapter functions.
   - (b) Split: stable options in v1.x root, experimental options in a
     `grpc/experimental` v0.x module.

2. **`encoding` package**: The `Codec` interface has changed. Is the
   current interface shape stable enough for v1.x?

3. **`credentials` package**: `TransportCredentials` is an interface.
   Has it been stable, or has it had method additions?

4. **The `Version` constant**: grpc-go exports `const Version = "1.X.Y"`.
   Every release changes this, and `gorelease` flags it. Do we:
   - (a) Remove the exported constant (use `debug.BuildInfo` instead).
   - (b) Move it to a `grpc/version` v0.x module.
   - (c) Make it a variable (`var Version`) — variables can change values.
   - (d) Accept the gorelease noise and document why.

5. **`grpc/stats`**: OTel-go-contrib imports this heavily (9 files).
   The `stats.Handler` interface is the OpenTelemetry instrumentation
   point. Is it stable enough for v1.x, or does it need v0.x?

## 5. Module Dependency Graph

```
stablerpc.io/grpc (v1.x)             ← stable core
  ├── stablerpc.io/grpc/codes        ← could be in-module or separate
  ├── stablerpc.io/grpc/status
  ├── stablerpc.io/grpc/metadata
  ├── stablerpc.io/grpc/credentials
  ├── stablerpc.io/grpc/encoding
  ├── stablerpc.io/grpc/keepalive
  ├── stablerpc.io/grpc/backoff
  ├── stablerpc.io/grpc/connectivity
  ├── stablerpc.io/grpc/peer
  └── stablerpc.io/grpc/grpclog

stablerpc.io/grpc/resolver (v0.x)    ← experimental, depends on core
stablerpc.io/grpc/balancer (v0.x)    ← experimental, depends on core + resolver
stablerpc.io/grpc/stats (v0.x)       ← experimental, depends on core + metadata
stablerpc.io/grpc/health (v0.x)      ← depends on core + generated protos
stablerpc.io/grpc/xds (v0.x)         ← depends on resolver + balancer + ...
stablerpc.io/grpc/test (v0.x)        ← test utilities
stablerpc.io/grpc/interop (v0.x)     ← interop testing
```

**Note:** Whether the Tier 1 packages are separate modules or
sub-packages of a single `stablerpc.io/grpc` module is a design
decision. A single module is simpler (one version number) but means
any instability in any sub-package forces a major version bump for
all. Separate modules are more granular but create dependency
management overhead.

**Recommendation (to be confirmed):** Start with a single v1.x module
containing all Tier 1 packages. They have been empirically stable
(the breakage in our SCORED_REPORT is almost entirely in Tier 2/3
packages). If we discover instability in a Tier 1 package during
replay, we can extract it into its own v0.x module.

## 6. The Replay Process

### Starting Point

- **grpc-go base version:** v1.49.0
- **stablerpc-go initial release:** v1.0.0
- **Replay window:** v1.49.0 → v1.79.0 (30 minor versions)

This window was chosen because:
- It starts with the Collector at ~v0.90.0 (grpc-go v1.59.0 is
  within range for retrospective testing)
- It covers the most consequential breaking changes (v1.58.0 SubConn
  sealing, v1.63.0 Dial deprecation, v1.66.0 stats rewrite, v1.69.0
  mass removals, v1.71.0 etcd panic, v1.74.0 ExitIdle)
- 30 versions is enough to prove (or disprove) the approach

### Version Mapping

| grpc-go | stablerpc-go | OTel Collector (approx) |
|---------|-------------|------------------------|
| v1.49.0 | v1.0.0 | — (before window) |
| v1.50.0 | v1.1.0 | — |
| v1.51.0 | v1.2.0 | — |
| ... | ... | ... |
| v1.59.0 | v1.10.0 | v0.90.0 |
| v1.63.0 | v1.14.0 | ~v0.100.0 |
| v1.66.0 | v1.17.0 | ~v0.110.0 |
| v1.70.0 | v1.21.0 | ~v0.120.0 |
| v1.73.0 | v1.23.0 | ~v0.130.0 |
| v1.76.0 | v1.26.0 | ~v0.140.0 |
| v1.79.0 | v1.30.0 | ~v0.147.0 |

### Per-Version Workflow

For each grpc-go minor version transition (e.g., v1.49.0 → v1.50.0):

1. **Diff**: Examine the `gorelease` output from SCORED_REPORT.md and
   the raw results in `results/`.

2. **Classify each incompatible change**:
   - Is it in a Tier 1 (stable) package? → Must be absorbed without
     breaking the v1.x API. Apply OTel-style interface evolution
     patterns (companion interfaces, functional options, type aliases).
   - Is it in a Tier 2/3 (v0.x) package? → Can be taken as-is. Bump
     the v0.x minor version.
   - Is it the `Version` constant? → Handle per our decided strategy.

3. **Apply the grpc-go changes** to the stablerpc-go tree, adapting
   as needed for the module structure.

4. **Run `gorelease`** against the previous stablerpc-go release for
   the v1.x module. It must pass clean.

5. **Tag the release** with the next stablerpc-go version.

6. **Document** what was done, what divergences were introduced, and
   why.

### Known Challenges in the Replay Window

From the SCORED_REPORT analysis, these are the versions that will
require the most careful handling:

| grpc-go Version | Score | Key Issue |
|----------------|-------|-----------|
| v1.51.0 | 3 | balancer/resolver changes |
| v1.52.1 (patch!) | 3 | `grpclbstate` package removal |
| v1.53.0 | 3 | channelz types removed |
| v1.56.0 | 4 | ALPN enforcement, credentials changes |
| v1.58.0 | 4 | `SubConn.Shutdown` added to interface |
| v1.60.0 | 4 | Stats handler changes, resolver changes |
| v1.63.0 | 4 | `Dial` deprecated, `NewClient` introduced |
| v1.64.1 (patch!) | 4 | `metadata.MD.String` removed |
| v1.66.0 | **5** | Mass removal: stats fields, encoding changes |
| v1.69.0 | 4 | 20+ removals across packages |
| v1.71.0 | 4 | Balancer API changes (etcd panic trigger) |
| v1.72.0 | 4 | More balancer changes |
| v1.74.0 | 4 | `ExitIdle` added to `balancer.Balancer` interface |

For Tier 2/3 packages in v0.x modules, these are simply version
bumps. For any changes that touch Tier 1 packages, we will need to
devise compatibility shims.

## 7. The Refactoring Tooling

We need scripts/programs that can:

### `cmd/stablerpc-init`
Given a grpc-go tag, produce the initial stablerpc-go tree:
- Create module directories with `go.mod` files
- Move/symlink packages to their new module homes
- Rewrite import paths (`google.golang.org/grpc` → `stablerpc.io/grpc`)
- Generate forwarding packages where needed (a package in the old
  location that re-exports from the new location, for internal use)
- Run `go build ./...` and `go test ./...` to verify

### `cmd/stablerpc-advance`
Given the current stablerpc-go state and the next grpc-go tag:
- Diff the grpc-go changes
- Apply them to the stablerpc-go tree (with import path rewriting)
- Flag any changes that touch v1.x-module packages for review
- Run `gorelease` on the v1.x module
- Report what needs human decision

### `cmd/stablerpc-check`
Verify the current state:
- Run `gorelease` on all modules
- Run `go build ./...` on all modules
- Run `go vet ./...` on all modules
- Report module version consistency

## 8. The Retrospective

After replaying all 30 versions, we validate the approach by building
the OpenTelemetry Collector against stablerpc-go:

For each Collector release in the window (v0.90.0 → v0.147.0):
1. Check out the Collector at that tag
2. Replace `google.golang.org/grpc` with the corresponding
   `stablerpc.io/grpc` version in `go.mod`
3. Run `go build ./...`
4. Verify no compilation errors

If this succeeds across the full range, we have demonstrated that a
user with "minimal needs" (the OpenTelemetry project) could have had
a stable gRPC dependency for the past ~3 years without any breakage.

**Caveat:** The Collector and its dependencies won't literally import
`stablerpc.io/grpc` — we'd need `go mod replace` directives to map
the old import paths to the new modules. This is the "hand-waving"
part: we're proving the API surface is stable, not that the module
paths are production-ready. If the joke lands, the real migration
would involve grpc-go adopting the multi-module structure upstream.

## 9. What Success Looks Like

1. **30 consecutive stablerpc-go v1.x releases** that all pass
   `gorelease` with zero incompatible changes in the stable module.

2. **The OTel Collector builds** against every corresponding
   stablerpc-go release without modification.

3. **A clear, reproducible process** that could be proposed to the
   grpc-go maintainers as a path forward.

4. **A document** showing exactly which grpc-go breaking changes were
   absorbed into v0.x modules vs. which required compatibility shims
   in v1.x, and how OTel's interface evolution patterns were applied.

## 10. What This Is NOT

- This is not a competing gRPC implementation. It's the same code.
- This is not a permanent fork. The goal is to demonstrate a path that
  grpc-go could adopt.
- This is not production-ready. Module paths are illustrative. The
  import rewriting is mechanical but incomplete (transitive
  dependencies would also need updating).
- This is not a criticism of grpc-go's *implementation* quality. The
  code is good. The versioning is the problem.

## 11. Immediate Next Steps

1. **Confirm the stable API subset** — review the Tier 1 list above
   and answer the Open Questions (Section 4).

2. **Decide module granularity** — single v1.x module for all Tier 1,
   or separate modules per package?

3. **Handle the `Version` constant** — pick a strategy.

4. **Begin with v1.49.0** — produce the initial stablerpc-go v1.0.0
   and verify `gorelease` is clean.

5. **Advance to v1.50.0** — first replay step. Score: 0 (no real
   breaks). Should be mechanical.

---

*"The best jokes are indistinguishable from good engineering."*
