# Why Not Just Use Connect?

*Companion document to [STABLERPC.md](./STABLERPC.md).*

---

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
`stablerpc.io/grpc` imports instead. Any project that changes the
module path — whether by rewriting the API or repackaging it —
inherits this migration cost. The difference is degree: Connect's
plugin generates a completely different API (different types, different
patterns), while stablerpc-go's plugin generates *identical code* with
different import paths. But the protoc pipeline change is real in both
cases, and we should be honest about that rather than pretending
"change import paths only" tells the whole story for users who
generate service stubs. (See [STABLERPC.md §4, Decision 5](./STABLERPC.md)
for the full protoc plugin design.)

## Why Connect Doesn't Solve the OTel Problem

The OTel ecosystem — the specific transmission vector problem described
in [STABLERPC.md §2](./STABLERPC.md) — cannot migrate to Connect. The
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
