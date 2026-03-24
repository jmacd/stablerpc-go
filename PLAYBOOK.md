# stablerpc-go Stability Playbook

The authoritative reference for every stabilization decision in the
stablerpc-go project. This document is the "construction manual" —
it tells you how to absorb an upstream grpc-go change into the
stablerpc-go module structure without breaking the v1.x API contract.

For each category of Go API element, a table describes the possible
upstream changes and the technique for handling them. The three
columns are:

- **I have a …** — the current state of the API element in
  stablerpc-go's v1.x module.
- **Upstream wants to …** — the change grpc-go made in a new release.
- **Technique** — what we do in stablerpc-go to absorb the change.

After the tables, each technique is explained in detail with code
examples drawn from the Go standard library, OTel SDK, and OTel
Collector patterns.

---

## Table of Contents

1. [Functions and Methods](#1-functions-and-methods)
2. [Interfaces](#2-interfaces)
3. [Structs](#3-structs)
4. [Constants and Variables](#4-constants-and-variables)
5. [Types (named types, type aliases)](#5-types)
6. [Packages](#6-packages)
7. [Technique Reference](#7-technique-reference)
8. [Decision Tree](#8-decision-tree)
9. [v0.x Modules](#9-v0x-modules)
10. [The v2 Escape Hatch](#10-the-v2-escape-hatch)
11. [Breaking Change Registry](#11-breaking-change-registry)

---

## 1. Functions and Methods

A function's signature is its API. You cannot change a function's
parameter types, parameter count, return types, or return count
without breaking callers. Even adding a variadic parameter breaks
code that assigns the function to a variable of the old type.

| I have a … | Upstream wants to … | Technique |
|---|---|---|
| Exported function `F(a A) R` | Add a parameter: `F(a A, b B) R` | **New function.** Add `FWithB(a A, b B) R`. Old `F` delegates to `FWithB` with zero-value `B`. See [§7.1](#71-new-function). |
| Exported function `F(a A) R` | Change a parameter type: `F(a A2) R` | **New function.** Add `FV2(a A2) R`. Old `F` wraps/delegates if possible, or is deprecated. See [§7.1](#71-new-function). |
| Exported function `F(a A) R` | Change a return type: `F(a A) R2` | **New function.** Add `FV2(a A) R2`. Old `F` wraps `R2` into `R` if possible, or is deprecated. See [§7.1](#71-new-function). With hindsight, use §7.1a: give clean name to permanent form. |
| Exported function `F(a A) R` | Remove it entirely | **Deprecate and retain.** Mark `F` as `// Deprecated:` but keep it compiling. Body can panic, return zero, or delegate to the replacement. See [§7.2](#72-deprecate-and-retain). |
| Exported method `T.M(a A) R` | Add a parameter | Same as function: **new method** `T.MWithB(a A, b B) R`. |
| Exported method `T.M(a A) R` | Remove it | **Deprecate and retain** on the concrete type. |
| Constructor `NewT(...) *T` | Change to return interface | **New constructor** `NewTV2(...) I`. Old `NewT` wraps. |

### Key Principle

> *"There is no backward-compatible change you can make to a function's
> signature."* — [Go Blog: Keeping Your Modules Compatible](https://go.dev/blog/module-compatibility)

The only safe moves are: add a new function, or deprecate the old one
while keeping it present.

---

## 2. Interfaces

Interfaces are the most dangerous API element in Go. Adding a method
to an interface breaks every external implementation. Removing a
method breaks every caller. Changing a method signature breaks both.

### 2a. Interfaces We Control (sealed)

These are interfaces where stablerpc-go provides the canonical
implementation and external implementations are not intended. They
can be sealed with an unexported method.

| I have a … | Upstream wants to … | Technique |
|---|---|---|
| Sealed interface `I` with method `M` | Add method `N` to `I` | **Functional option extension.** Add `NFunc` type and `WithN(NFunc)` option to the constructor. The sealed implementation gains the new method internally. External code is not affected because it cannot implement `I`. See [§7.3](#73-sealed-interface-extension). |
| Sealed interface `I` with method `M` | Change `M`'s signature | **New method + delegation.** Add `MV2` with the new signature. Old `M` delegates to `MV2` internally. The sealed constructor accepts either. See [§7.3](#73-sealed-interface-extension). |
| Sealed interface `I` with method `M` | Remove `M` | **Deprecate on interface, no-op on implementation.** Keep `M` in the interface definition. The sealed implementation returns zero/no-op. Mark `M` as `// Deprecated:`. See [§7.2](#72-deprecate-and-retain). |

#### How to Seal an Interface

```go
// Sealed: external implementations prevented.
type Factory interface {
    CreateWidget() (Widget, error)
    unexportedSeal() // prevents external implementation
}
```

The `unexportedSeal()` method makes it impossible for code outside
the package to satisfy the interface. All instances come through
package-provided constructors.

#### Evolving Sealed Interfaces: Constructors and Functional Options

The preferred mechanism for evolving a sealed interface is through
**constructors with functional options**, not by adding methods directly
to the interface (even though gorelease permits it). This is because:

1. **Deprecation.** A functional option like `WithExitIdle(func())` can
   be marked `// Deprecated:` and users can migrate away with `go fix`.
   An embedded struct field or directly-added interface method cannot be
   deprecated in a way that allows clean migration.

2. **Visibility.** New constructor options are visible in the constructor
   signature and documentation. Methods added to a sealed interface are
   less visible — users may not notice the new capability.

3. **Composability.** Each `MethodFunc` type corresponds to exactly one
   method. Users can compose implementations by passing individual
   functions, embedding `MethodFunc` types for no-op defaults, or
   using `nil` for explicit no-op behavior.

The pattern, modeled after the [OTel Collector Component Interface
Guidelines](https://github.com/open-telemetry/opentelemetry-collector/pull/14532):

```go
// Each method has a corresponding function type.
type CreateWidgetFunc func(ctx context.Context) (Widget, error)

// The function type satisfies the method via a method implementation.
// nil means no-op.
func (f CreateWidgetFunc) CreateWidget(ctx context.Context) (Widget, error) {
    if f == nil {
        return defaultWidget, nil
    }
    return f(ctx)
}

// Constructor uses functional options.
func NewFactory(opts ...FactoryOption) Factory

// New capabilities are added as new options + new function types.
type CreateGadgetFunc func(ctx context.Context) (Gadget, error)
func WithGadget(f CreateGadgetFunc) FactoryOption
```

This is superior to embedding a base type (`BaseFactory`) because:
- Functions can be deprecated; embedded fields cannot.
- `nil` function types provide automatic no-op behavior.
- New capabilities are explicit opt-in via constructor options.

**Source:** [OTel Collector Component Interface Guidelines](https://github.com/open-telemetry/opentelemetry-collector/pull/14532),
[`net/http.HandlerFunc`](https://pkg.go.dev/net/http#HandlerFunc),
[Functional Options Pattern](https://commandcenter.blogspot.com/2014/01/self-referential-functions-and-design.html).

**Important:** Sealing does **not** prevent embedding. A struct that
embeds a sealed interface value still satisfies the interface — the
embedded value provides the unexported method. This is why sealing is
safe for interfaces like `ServerStream` that are widely wrapped via
embedding: existing `type wrappedStream struct { grpc.ServerStream }`
code continues to compile unchanged.

#### Converting an Open Interface to Sealed

When an upstream interface was originally open (external
implementations expected) but we need to evolve it safely, we can
seal it retroactively in stablerpc-go. The key requirement is that
existing wrapping patterns must continue to work. The approach:

1. Add the sealing method to the interface.
2. Provide a functional wrapper constructor for the common wrapping
   use case.
3. Embedding wrappers continue to compile (embedding satisfies the
   unexported method).
4. Direct (non-embedding) implementations break — this is part of
   the one-time migration cost from grpc-go to stablerpc-go.

Example for `ServerStream`:

```go
// ServerStream is sealed. Wrap with WrapServerStream.
type ServerStream interface {
    SetHeader(metadata.MD) error
    SendHeader(metadata.MD) error
    SetTrailer(metadata.MD)
    Stream
    privateServerStream() // sealing method
}

// WrapServerStream returns a ServerStream that delegates to base
// with overrides applied via options.
func WrapServerStream(base ServerStream, opts ...ServerStreamOption) ServerStream

type ServerStreamOption func(*serverStreamConfig)
func WithServerStreamContext(ctx context.Context) ServerStreamOption
```

**Source:** [Go Blog](https://go.dev/blog/module-compatibility#working-with-interfaces),
[`testing.TB`](https://github.com/golang/go/blob/83b181c68bf332ac7948f145f33d128377a09c42/src/testing/testing.go#L564-L567),
[OTel Collector `component.Component`](https://github.com/open-telemetry/opentelemetry-collector/blob/main/component/component.go),
[OTel Collector Component Interface Guidelines](https://github.com/open-telemetry/opentelemetry-collector/pull/14532).

### 2b. Interfaces Users Implement (open)

These are interfaces that external code is expected to implement:
custom resolvers, custom balancers, stats handlers, credentials.
We cannot seal them — users need to provide their own implementations.

**Design preference:** An interface that users implement should
ideally have been a **sealed interface with a constructor** from the
start. If the package controls the construction (e.g., a builder
pattern), sealing is possible and preferred. Open interfaces are a
last resort for cases where external construction is genuinely needed.

When an open interface must exist, evolution uses **companion
interfaces** for new capabilities. The embedded no-op base pattern
(§7.5) is a pragmatic fallback but has a significant limitation:
**embedded struct fields cannot be deprecated.** A function like
`WithExitIdle(func())` can be deprecated and migrated away from;
an embedded `BaseBalancer` field is permanent.

| I have a … | Upstream wants to … | Technique |
|---|---|---|
| Open interface `I` with method `M` | Add method `N` to `I` | **Companion interface.** Define `I2` with method `N`. Consumers type-assert `I` to `I2` at runtime. Old implementations continue to work — they just don't satisfy `I2`. See [§7.4](#74-companion-interface). |
| Open interface `I` with method `M` | Add method `N` to `I` (and all implementations *must* have it) | **Embedded no-op base** (pragmatic) or **sealed constructor** (preferred, if feasible). See [§7.5](#75-embedded-no-op-base). |
| Open interface `I` with method `M` | Change `M`'s signature | **Companion interface** `I2` with `MV2(newSig)`. Consumers try `I2` first, fall back to `I`. See [§7.4](#74-companion-interface). |
| Open interface `I` with method `M` | Remove `M` from `I` | **Never remove from an open interface.** Keep `M`. If upstream removed it, we diverge. Mark `M` as `// Deprecated:` but retain it. |
| Open interface `I` on a **hot path** | Wholesale redesign: change signatures, event types, semantics | **Versioned constructor with runtime deprecation.** Seal the interface, provide `NewHandlerV1(callbacks) (I, error)`. Introduce `NewHandlerV2` when the API evolves. V1 is deprecated, then returns an error. Builds never break; users migrate at their pace. Data types stay concrete — zero per-event overhead. See [§7.16](#716-versioned-constructor-with-runtime-deprecation). |

#### Hindsight: Should This Have Been Sealed?

When reviewing an open interface that has undergone breaking changes,
ask: *could this have been a sealed interface with a constructor?*

For example, gRPC's `balancer.Balancer` is implemented by users —
but only through a `Builder.Build()` factory. If `Balancer` had been
sealed from the start with `NewBalancer(opts ...BalancerOption)`,
every evolution (V2 methods, ExitIdle) would have been a new option,
not a breaking interface change. The constructor/options pattern
is always preferable when the package controls the construction path.

#### The Companion Interface Pattern

```go
// Original interface (v1.0.0)
type Handler interface {
    Handle(ctx context.Context) error
}

// Evolution (v1.5.0): new capability
type HandlerV2 interface {
    HandleWithMetadata(ctx context.Context, md Metadata) error
}

// Consumer code:
func process(h Handler) {
    if h2, ok := h.(HandlerV2); ok {
        h2.HandleWithMetadata(ctx, md)
    } else {
        h.Handle(ctx)
    }
}
```

**Source:** [Go Blog `archive/tar` example](https://go.dev/blog/module-compatibility#working-with-interfaces),
[OTel Collector `extensionmiddleware`](https://github.com/open-telemetry/opentelemetry-collector/blob/main/extension/extensionmiddleware/client.go).

#### The Embedded No-Op Base Pattern

```go
// Package embedded provides base types for interface implementers.
package embedded

// Span is embedded in trace.Span.
// Embed this in your implementation to get no-op defaults for new methods.
type Span interface{ span() }

// --- in the trace package ---

type Span interface {
    embedded.Span  // sealing + forward-compatibility
    End(options ...SpanEndOption)
    AddEvent(name string, options ...EventOption)
    // ...future methods added here; embedded.Span provides no-ops
}
```

Implementers embed `embedded.Span` in their struct. When a new method
is added to the `Span` interface, the embedded type already satisfies
it (via the unexported method), so the struct continues to compile.
The implementer can then override the new method at their leisure.

**Source:** [OTel Go SDK `trace/embedded`](https://github.com/open-telemetry/opentelemetry-go/blob/main/trace/embedded/embedded.go),
[OTel Go SDK `trace.Span`](https://github.com/open-telemetry/opentelemetry-go/blob/main/trace/span.go).

#### The MethodFunc Pattern (Collector)

Every method in a public interface has a corresponding function type:

```go
type StartFunc func(context.Context, Host) error

func (f StartFunc) Start(ctx context.Context, host Host) error {
    if f == nil {
        return nil
    }
    return f(ctx, host)
}
```

This provides:
- **Nil-safe no-op**: unset `StartFunc` fields do nothing.
- **Embeddable**: a struct embedding `StartFunc` inherits `Start()`.
- **Composable**: test helpers embed all `<Method>Func` types to get a
  complete no-op implementation; tests override only what they need.

**Source:** [OTel Collector `component.StartFunc`](https://github.com/open-telemetry/opentelemetry-collector/blob/main/component/component.go).

---

## 3. Structs

Structs are more forgiving than interfaces, but still have pitfalls.
The key dangers are: exported field removal, type changes, and
comparability loss.

| I have a … | Upstream wants to … | Technique |
|---|---|---|
| Exported struct `S` with field `F T` | Add a new field `G U` | **Safe if zero-value preserves behavior.** Just add it. Ensure `G`'s zero value means "use default / no change." See [§7.6](#76-safe-field-addition). |
| Exported struct `S` with field `F T` | Add field `G U` where `U` is not comparable (slice, map, func) | **Comparability guard.** If `S` was previously comparable, this is a breaking change. Add `_ [0]func()` to `S` *before* this happens (preemptively kill comparability). Or, move `S` to accessor-method style. See [§7.7](#77-comparability-guard). |
| Exported struct `S` with field `F T` | Remove field `F` | **Deprecate and retain.** Keep `F` in the struct. Mark `// Deprecated:`. Internal code stops using it. See [§7.2](#72-deprecate-and-retain). |
| Exported struct `S` with field `F T` | Change `F`'s type to `T2` | **New field.** Add `F2 T2`. Deprecate `F`. Internal code uses `F2`. If `F` and `F2` are both set, `F2` wins. See [§7.8](#78-field-type-migration). |
| Exported struct `S` with field `F T` | Make `S` opaque (all fields unexported) | **Major migration.** Add accessor methods. Deprecate direct field access. This is a multi-release transition. See [§7.9](#79-opaque-struct-migration). |

### Key Principle: Interfaces at the API Boundary

> *Struct fields that cross the boundary between library and user should
> be interface types, not concrete types.* A concrete type in a public
> struct field locks the API to that exact type forever — changing it is
> always a breaking change. An interface type absorbs evolution: the
> library can change the concrete implementation behind the interface
> without changing the field's type.

This applies especially to types whose concrete representation is
still evolving internally. For example, a channelz identifier that
starts as `int64` and later becomes a struct should be exposed as
`interface{}` (or a purpose-built interface) from introduction:

```go
// BAD: field type locks to int64 forever
type BuildOptions struct {
    ChannelzParentID int64  // breaks when changed to *Identifier
}

// GOOD: interface absorbs type evolution
type BuildOptions struct {
    ChannelzParentID interface{}  // int64, *Identifier, Identifier all work
}
```

Internal code type-asserts to get the concrete value. Users pass
whatever the current version expects. The field type never changes.

This principle generalizes beyond structs: **any type that crosses
the library/user boundary should be an interface unless the concrete
type is provably stable.** Concrete types are appropriate for simple
values (string, int, bool, error) and types defined in the standard
library. For library-defined types that may evolve, use interfaces.

This is consistent with the [OTel Collector Component Interface
Guidelines](https://github.com/open-telemetry/opentelemetry-collector/pull/14532):
public interfaces must refer to other public interfaces, not concrete
types.

### Comparability Principle

> *"If all the field types in a struct are comparable, then the overall
> struct type is comparable too. Adding a new field of uncomparable type
> will make the overall struct type non-comparable, breaking any code
> that compares values of that struct type."* — [Go Blog](https://go.dev/blog/module-compatibility#maintaining-struct-compatibility)

---

## 4. Constants and Variables

| I have a … | Upstream wants to … | Technique |
|---|---|---|
| Exported `const C = value` (integer) | Change its value | **This is a breaking change** (value may be used in array types: `var a [C]int`). Convert to `var` or `func`. See [§7.10](#710-const-to-func). |
| Exported `const C = value` (string) | Change its value | **Technically flagged** by gorelease, but string constants can't be used in array types. Convert to `func C() string` for clean gorelease. See [§7.10](#710-const-to-func). |
| Exported `var V = value` | Change its value | **Not detectable by gorelease.** Var values are not part of the API surface. Safe. |
| Exported `const C` | Remove it | **Deprecate and retain.** Keep the constant, mark deprecated. |
| Exported `const` block (iota) | Add new values | **Safe** if added at the end. Inserting in the middle changes subsequent iota values — breaking. |
| Exported sentinel `const C_N` | Add `const C_N+1` | **Additive sentinel.** Always safe. See [§7.12](#712-additive-sentinel-constants). |

### The Version Constant Problem

grpc-go exports `const Version = "1.X.Y"`. This changes every release.
stablerpc-go converts this to:

```go
// Version returns the version of the stablerpc-go module.
func Version() string { return version }

// version is the current version. Not exported as a constant
// to avoid gorelease flagging value changes.
var version = "1.0.0"
```

Function return values are not part of the API surface. Problem solved.

Note: an alternative would be to use the additive sentinel pattern
(§7.12) with versioned constants (`Version_1_0_0 = "1.0.0"`,
`Version_1_15_0 = "1.15.0"`, ...) plus a `var Version` pointing at
the latest. However, this creates an unbounded accumulation of symbols
for something nobody actually needs as individual constants. The
const-to-func technique is cleaner here because consumers want the
*current* version string, not the ability to refer to historical
version strings by name. The additive sentinel pattern is better
suited for compile-time compatibility gates where the question is
"does this capability exist?" not "what is the value?"

---

## 5. Types

| I have a … | Upstream wants to … | Technique |
|---|---|---|
| Exported type `type T = U` (alias) | Change `U` | **Breaking.** Treat as a type removal + addition. |
| Exported type `type T U` (named) | Change underlying type `U` | **Breaking.** Add `type T2 U2`. Provide conversion functions. Deprecate `T`. |
| Exported type `type T struct{...}` | See [§3 Structs](#3-structs). | — |
| Exported type `type T interface{...}` | See [§2 Interfaces](#2-interfaces). | — |
| No type exists | Add a new exported type | **Always safe.** |
| Exported type `T` | Remove it | **Deprecate and retain.** Keep `T`, mark deprecated. If `T` is truly unused, it can remain as a deprecated stub. |
| Exported type in package A | Move to package B | **Type alias.** In package A: `type T = B.T`. Old import paths continue to work. See [§7.11](#711-type-alias-forwarding). |

---

## 6. Packages

| I have a … | Upstream wants to … | Technique |
|---|---|---|
| Package `foo` in v1.x module | Remove the package | **Never remove from v1.x.** If upstream removed it, keep it as a deprecated stub with a doc comment pointing to the replacement. |
| Package `foo` in v1.x module | Rename to `bar` | **Type-alias forwarding.** New package `bar` has the real code. Old package `foo` re-exports everything via type aliases and var/func wrappers. See [§7.11](#711-type-alias-forwarding). |
| Package `foo` in v0.x module | Remove the package | **Allowed.** v0.x permits breaking changes. Bump minor version. |
| No package exists | Add a new package | **Always safe** in any module. |
| Package `foo` in v1.x module | Move to a v0.x module | **Type-alias forwarding.** Move code to v0.x. v1.x package becomes a forwarding shim. |

---

## 7. Technique Reference

### 7.1 New Function

When a function's signature must change, add a new function. The old
function delegates to the new one (or vice versa).

```go
// v1.0.0
func Dial(target string, opts ...DialOption) (*ClientConn, error) { ... }

// v1.14.0 — upstream added NewClient as replacement
func NewClient(target string, opts ...DialOption) (*ClientConn, error) { ... }

// Old function delegates:
func Dial(target string, opts ...DialOption) (*ClientConn, error) {
    // Deprecated: Use NewClient instead.
    return NewClient(target, opts...)
}
```

#### 7.1a Hindsight Naming (History Rewrite Variant)

When replaying history with perfect hindsight, we know which
signature will persist. Give the *permanent* form the clean name
and the *transient* form the versioned name. This minimizes churn
for all callers after the transition.

```go
// stablerpc-go v1.0.0 — we know this signature will change at v1.0.2,
// so we introduce the v1.0.0-era form under a versioned name:
func GetServiceInfoV1() map[string]*ServiceInfo { ... }

// stablerpc-go v1.0.2 — upstream changes return type.
// The permanent form gets the clean name:
func GetServiceInfo() map[string]ServiceInfo { ... }

// GetServiceInfoV1 wraps GetServiceInfo for v1.0.0 callers:
// Deprecated: Use GetServiceInfo instead.
func GetServiceInfoV1() map[string]*ServiceInfo {
    m := s.GetServiceInfo()
    ret := make(map[string]*ServiceInfo, len(m))
    for k, v := range m {
        v := v
        ret[k] = &v
    }
    return ret
}
```

**When to use:** Only when rewriting history from the start. We have
hindsight about which form is permanent. A v1.0.0 caller should use
`GetServiceInfoV1()`; migration notes explain that `GetServiceInfo()`
is the forward-looking API starting at v1.0.2. The companion
interface pattern (§7.4) applies similarly — `ServiceInfoProvider`
gets the permanent signature, `ServiceInfoProviderV1` the transient.

### 7.2 Deprecate and Retain

Mark the symbol as deprecated but keep it compiling. Go's `//
Deprecated:` comment is recognized by tooling (gopls, staticcheck)
but does not break compilation.

```go
// Deprecated: Use NewClient instead. Will be retained for compatibility.
func Dial(target string, opts ...DialOption) (*ClientConn, error) {
    return NewClient(target, opts...)
}
```

**Critical rule:** Deprecated symbols are never *removed* from the
v1.x module. They may become no-ops, stubs, or thin wrappers, but
they remain present and compilable.

### 7.3 Sealed Interface Extension

When the interface is sealed (has an unexported method), new methods
can be added to the interface definition because only our
constructors produce implementations. The constructor is extended via
functional options.

```go
// v1.0.0
type Factory interface {
    Create() (Widget, error)
    private()
}

func NewFactory(opts ...FactoryOption) Factory { ... }

// v1.5.0 — add CreateV2 capability
type CreateV2Func func(context.Context) (Widget, error)

func WithCreateV2(f CreateV2Func) FactoryOption { ... }

// The Factory interface gains CreateV2:
type Factory interface {
    Create() (Widget, error)
    CreateV2(context.Context) (Widget, error)  // new
    private()
}
// This is safe: no external code can implement Factory.
```

### 7.4 Companion Interface

When the interface is open (users implement it), define a new
interface for new capabilities. Consumers type-assert at runtime.

```go
// v1.0.0
type Resolver interface {
    Resolve(target string) ([]Address, error)
}

// v1.10.0 — upstream wants context support
type ResolverV2 interface {
    ResolveContext(ctx context.Context, target string) ([]Address, error)
}

// Consumer code:
func resolve(r Resolver, ctx context.Context, target string) ([]Address, error) {
    if r2, ok := r.(ResolverV2); ok {
        return r2.ResolveContext(ctx, target)
    }
    return r.Resolve(target)
}
```

### 7.5 Embedded No-Op Base

When you want all implementations to automatically satisfy a new
method (with no-op behavior), provide an embeddable base type.

```go
// Package embedded
type Handler interface{ handler() }

// Package stats
type Handler interface {
    embedded.Handler
    HandleRPC(context.Context, RPCStats)
    HandleConn(context.Context, ConnStats)
    // v1.10.0: new method, no-op via embedded.Handler
    TagRPC(context.Context, *RPCTagInfo) context.Context
}
```

Implementers who embed `embedded.Handler` get `TagRPC` for free (as
a no-op). They override it when ready.

### 7.6 Safe Field Addition

Add a new field whose zero value preserves existing behavior.

```go
// v1.0.0
type ServerConfig struct {
    MaxRecvMsgSize int
}

// v1.5.0
type ServerConfig struct {
    MaxRecvMsgSize int
    MaxSendMsgSize int  // zero means "use default (math.MaxInt32)"
}
```

### 7.7 Comparability Guard

Preemptively prevent struct comparison to allow future non-comparable
fields.

```go
type doNotCompare [0]func()

type Address struct {
    doNotCompare  // prevents == and use as map key
    Addr     string
    Metadata interface{}
}
```

If the struct was already comparable and users depend on `==`, this
is itself a breaking change. Apply it *before* the first non-comparable
field is added — ideally at module creation time.

**Application to stablerpc-go:** At v1.0.0, audit all exported structs.
Any struct that might receive non-comparable fields in future grpc-go
releases gets `doNotCompare` preemptively. The SCORED_REPORT identifies
13 historical comparability breaks — those structs are prime candidates.

### 7.8 Field Type Migration

```go
// v1.0.0
type CallInfo struct {
    CompressorType string
}

// v1.8.0 — upstream changed type
type CallInfo struct {
    // Deprecated: Use Compressor instead.
    CompressorType string
    Compressor     Compressor  // new type
}
```

### 7.9 Opaque Struct Migration

Multi-release transition from exported fields to accessor methods.

```go
// v1.0.0 — fields exported
type Peer struct {
    Addr     net.Addr
    AuthInfo credentials.AuthInfo
}

// v1.5.0 — add accessors, deprecate fields
type Peer struct {
    // Deprecated: Use GetAddr().
    Addr     net.Addr
    // Deprecated: Use GetAuthInfo().
    AuthInfo credentials.AuthInfo
}
func (p *Peer) GetAddr() net.Addr               { return p.Addr }
func (p *Peer) GetAuthInfo() credentials.AuthInfo { return p.AuthInfo }

// v2.0.0 (if ever needed) — fields unexported
type Peer struct {
    addr     net.Addr
    authInfo credentials.AuthInfo
}
```

### 7.10 Const-to-Func

Convert an exported constant to a function to avoid gorelease
flagging value changes.

```go
// BEFORE (breaks gorelease every release)
const Version = "1.49.0"

// AFTER (gorelease-clean)
func Version() string { return "1.0.0" }
```

For integer constants used as iota-style enumerations, values should
not change. If they must, convert to `var`.

### 7.11 Type-Alias Forwarding

When a type moves between packages, the old package re-exports it.

```go
// Old location: stablerpc.io/grpc/grpclbstate
package grpclbstate

import "stablerpc.io/grpc/balancer/grpclb/state"

// Deprecated: Use state.State instead.
type State = state.State

// Deprecated: Use state.Set instead.
func Set(state State) { state.Set(state) }
```

### 7.12 Additive Sentinel Constants

**Pattern:** Define a series of boolean constants that accumulate over
time. Each new version adds a new constant; old constants are never
removed. Generated or dependent code references the *latest* constant
as a compile-time assertion that it was built against a compatible
version of the library.

**When to use:** When you need a compile-time compatibility gate — a
mechanism that makes builds fail clearly and immediately if a consumer
was generated for a newer API than the library provides, rather than
failing subtly at runtime.

**Real-world example:** grpc-go's `SupportPackageIsVersion` constants.
The `protoc-gen-go-grpc` codegen plugin emits:

```go
const _ = grpc.SupportPackageIsVersion9
```

in every generated `_grpc.pb.go` file. If the consumer compiles against
an older grpc-go that only defines up to `SupportPackageIsVersion7`,
the build fails with an undefined symbol error — an unambiguous signal
to upgrade grpc-go. The grpc-go library accumulates all versions:

```go
const (
    SupportPackageIsVersion3 = true
    SupportPackageIsVersion4 = true
    SupportPackageIsVersion5 = true
    SupportPackageIsVersion6 = true
    SupportPackageIsVersion7 = true
    SupportPackageIsVersion8 = true
    SupportPackageIsVersion9 = true
)
```

**Why it works:** Adding a constant is always backward compatible.
Code referencing `SupportPackageIsVersion4` continues to compile
against a library that defines versions 3–9. The gate is one-
directional: it prevents using *too-new* generated code with a
*too-old* library, but never prevents the reverse.

**Stability properties:**
- Constants are never removed (accumulated forever)
- Values never change (`true` always)
- The symbol name encodes the version, not the value
- No gorelease issues: pure additions

**When NOT to use:** When the consumer needs the *value* (e.g., the
version string "1.79.1"). Sentinel constants encode existence/absence
(binary: "does this capability exist?"), not data. For evolving values,
use [§7.10 Const-to-Func](#710-const-to-func) instead.

### 7.13 Remove-and-Replace with Stable Signature

When an exported symbol's signature mutates multiple times across
the v1.x lifetime, the cleanest hindsight fix is to **remove the
upstream definition entirely** and provide a patch with the original
(initial) signature as a no-op stub.

```go
// grpc-go history:
// v1.12.0: func WithChannelzParentID(id int64) DialOption
// v1.46.0: func WithChannelzParentID(id *channelz.Identifier) DialOption
// v1.63.0: func WithChannelzParentID(id channelz.Identifier) DialOption

// stablerpc-go (all versions):
// Patch removes upstream definition, provides:
func WithChannelzParentID(_ int64) DialOption {
    return EmptyDialOption{} // stable no-op with original signature
}
```

**When to use:** When (a) the symbol's signature changed 2+ times,
(b) it references types that move between packages (e.g., `channelz.
Identifier` moved from `channelz/` to `internal/channelz/`), and
(c) the feature is experimental/optional enough that a no-op is
acceptable. The patch file provides the initial signature, which is
stable across all versions because it's our code, not upstream's.

**Contrast with §7.2 (Deprecate and Retain):** §7.2 keeps the
upstream code and marks it deprecated. §7.13 *removes* the upstream
code and substitutes a fixed version. Use §7.13 when the upstream
code's type dependencies are themselves unstable.

**Toolkit action:** `remove-func` (applied via condition on the
problematic type reference, e.g., `file_contains dialoptions.go
channelz.Identifier`), followed by a version-layered patch file
providing the stable definition.

### 7.14 Subpackage Retention

When upstream removes an entire subpackage but retained root-package
symbols need types from it, the subpackage must be preserved as a
deprecated stub.

```go
// Package naming defines the naming API for gRPC.
//
// Deprecated: please use package resolver instead.
// This package is retained for backward compatibility.
package naming

type Resolver interface {
    Resolve(target string) (Watcher, error)
}

type Watcher interface {
    Next() ([]*Update, error)
    Close()
}
```

**When to use:** When a root-package symbol (e.g., `RoundRobin(
naming.Resolver) Balancer`) references types from the removed
package. The subpackage is kept as a minimal type-only stub — no
implementations, just the type definitions needed to make the
root-package signature compile.

**Important gorelease consideration:** The retained subpackage
must be present in the module zip for gorelease to resolve it.
The patch system handles this via subdirectory patches (e.g.,
`patches/v1.30.0/naming/naming.go`).

### 7.15 `//go:fix inline` Forwarding

**Pattern:** Every compatibility wrapper, type alias, and retained
constant is annotated with `//go:fix inline`. This makes the
compatibility layer self-documenting AND machine-executable: the
Go 1.26+ `go fix` command automatically replaces calls to deprecated
functions with their forwarding bodies.

**Two purposes simultaneously:**
1. **API compatibility** — the wrapper compiles and works at runtime
2. **Migration path** — `go fix ./...` rewrites callers to the modern API

```go
// Deprecated: use WithDefaultServiceConfig instead.
//go:fix inline
func WithBalancerName(name string) DialOption {
    return WithDefaultServiceConfig(
        fmt.Sprintf(`{"loadBalancingPolicy":"%s"}`, name))
}

// Deprecated: use InvalidSecurityLevel.
//go:fix inline
const Invalid = InvalidSecurityLevel

// Deprecated: use mem.BufferPool.
//go:fix inline
type SharedBufferPool = mem.BufferPool
```

**How it works:** Go 1.26's `go fix` includes a source-level inliner
(https://go.dev/blog/inliner). When it encounters a call to a function
annotated with `//go:fix inline`, it replaces the call site with the
function body, handling parameter substitution, import management,
side-effect safety, and all other correctness concerns. Works for
functions, type aliases, and constants.

**When to use:** On every compatibility wrapper in stablerpc-go.
This is not optional — it is the migration mechanism. The compatibility
patches ARE the migration instructions expressed as Go code.

**Migration workflow for users:**
```bash
# Switch imports from grpc-go to stablerpc-go
# (import rewriting tool or manual)
go get go.stablerpc.io/grpc@v1.X.Y

# Modernize deprecated API usage — the Go toolchain does this
go fix ./...
```

**Architecture:** stablerpc-go's compatibility layer serves both the
internal convergence process (Problem 1: transform grpc-go → stablerpc-go)
and external user migration (Problem 2: transform user code). The AST
toolkit handles Problem 1. `go fix` with `//go:fix inline` handles
Problem 2, using the Go team's toolchain — no custom migration binary.

### 7.16 Versioned Constructor with Runtime Deprecation

**Pattern:** When an interface crosses the library/user boundary on a
**hot path** (high-frequency calls like per-message stats), wrapping
every data type in an adapter interface adds measurable overhead. But
the interface still needs to evolve. The solution: keep the data types
concrete (zero overhead), and put the evolution seam in the
**constructor** — the cold path.

**The Problem.** Open interfaces (user-implemented) cannot evolve: adding
a method breaks every implementation. Converting to a sealed interface
with per-event adapters works (§7.3) but costs an allocation per event
on hot paths. We need evolution without per-event overhead.

**The Solution.** Seal the interface and construct it via versioned
factory functions that return `(Interface, error)`. The error channel
is the deprecation path. Concrete event types stay concrete. The
factory runs once (cold path); the per-event path pays nothing.

```go
// ── The sealed interface ─────────────────────────────
type Handler interface {
    privateHandler()
    // Internal methods — not part of the public API.
    // The interface IS the public API; the constructor is the
    // public creation point.
}

// ── V1: Original API ─────────────────────────────────
type V1Callbacks struct {
    HandleRPC  func(context.Context, RPCStats)
    HandleConn func(context.Context, ConnStats)
    TagRPC     func(context.Context, *RPCTagInfo) context.Context
    TagConn    func(context.Context, *ConnTagInfo) context.Context
}

// NewHandlerV1 constructs a stats Handler from V1 callbacks.
// Deprecated: use NewHandlerV2. Will return an error in a future
// release.
func NewHandlerV1(c V1Callbacks) (Handler, error) {
    return &v1Handler{c}, nil
}

// ── V2: Evolved API ──────────────────────────────────
// Introduced when upstream changes require new event types
// or different callback signatures.
type V2Callbacks struct {
    HandleRPC  func(context.Context, RPCStatsV2)
    HandleConn func(context.Context, ConnStats)
    TagRPC     func(context.Context, *RPCTagInfoV2) context.Context
    TagConn    func(context.Context, *ConnTagInfo) context.Context
}

func NewHandlerV2(c V2Callbacks) (Handler, error) {
    return &v2Handler{c}, nil
}
```

**The Lifecycle:**

| Phase | V1 Constructor | V2 Constructor | User Impact |
|-------|---------------|---------------|-------------|
| v1.0 | Returns handler | Not yet defined | Only option |
| v1.66.0 | Returns handler, marked `// Deprecated:` | Returns handler | `go vet` warns |
| v1.80.0 | Returns `ErrHandlerVersionUnsupported` | Returns handler | Runtime error guides migration |
| v1.90.0+ | Returns error | Returns handler, `// Deprecated:` | V3 introduced |

**Why this works:**

1. **Build never breaks.** `NewHandlerV1` always compiles. The
   function signature `(V1Callbacks) (Handler, error)` never changes.
   Deprecation is a runtime signal, not a compile-time break.

2. **Hot path pays nothing.** Concrete event types (`*stats.Begin`,
   `*stats.InPayload`) are allocated once and passed by pointer.
   No adapter wrapping, no interface indirection on the per-message
   path. The sealed `Handler` interface is constructed once at startup.

3. **Evolution is unlimited.** Each version can have completely
   different callback signatures, event types, and semantics. V2
   doesn't need to be compatible with V1 — they share only the
   sealed `Handler` interface.

4. **Deprecation is controlled.** The `(Handler, error)` return lets
   the library signal end-of-life at runtime. Users who ignore
   `// Deprecated:` warnings for N releases get a clear error, not a
   broken build. This aligns with Go's deprecation philosophy: warn,
   don't break.

5. **Library-internal dispatch is clean.** The library checks the
   handler version once at registration time and dispatches events
   through the right internal path. No per-event type assertions.

**When to use this technique:**

- The interface crosses the library/user boundary (user implements it)
- The interface is on a **hot path** (per-message, per-request)
- Per-event interface wrapping would add measurable overhead
- The evolution is in the **callback contract**, not individual data types
- You want controlled, multi-release deprecation cycles

**When NOT to use this technique:**

- Cold-path interfaces (resolver, balancer) — use sealed interfaces
  with functional options (§7.3) instead. The overhead is negligible
  and the API is cleaner.
- Data types that evolve independently — use field retention (§7.2)
  or companion interfaces (§7.4).

**Comparison with other techniques:**

| Technique | Overhead | Evolution | Deprecation |
|-----------|----------|-----------|-------------|
| §7.3 Sealed + options | 1 alloc/event | Via constructor options | Option-level |
| §7.4 Companion interface | 0 | Via type assertion | Interface-level |
| §7.16 Versioned constructor | 0 | Via new constructor | Constructor-level, runtime error |

**Source:** Inspired by the OTel Collector's extensionmiddleware pattern
(open interfaces paired with versioned extension points), adapted for
high-frequency paths where per-event overhead matters.

---

## 8. Decision Tree

When the agent encounters an incompatible change from upstream
grpc-go, follow this tree:

```
1. Is the change in a v0.x module package?
   └─ YES → Take it as-is. Bump v0.x minor version. Done.
   └─ NO → continue.

2. Is it a constant value change?
   └─ YES → Was the constant already converted to func/var?
            └─ YES → Update the value. Done (no API break).
            └─ NO  → Convert to func/var now. This is itself
                      a one-time API break — must be done at
                      v1.0.0 or at a major version bump.

3. Is it a function/method signature change?
   └─ YES → Add a new function (§7.1). Deprecate old (§7.2).

4. Is it a function/method removal?
   └─ YES → Deprecate and retain as stub (§7.2).

5. Is it an interface method addition?
   └─ YES → Is the interface sealed?
            └─ YES → Extend via functional option (§7.3).
            └─ NO  → Use companion interface (§7.4)
                      or embedded no-op base (§7.5).

6. Is it an interface method removal?
   └─ YES → Keep the method. Deprecate it. Diverge from upstream.

7. Is it a struct field addition?
   └─ YES → Is the new field comparable?
            └─ YES → Add it (§7.6). Safe.
            └─ NO  → Does the struct have a comparability guard?
                      └─ YES → Add it. Safe.
                      └─ NO  → Add comparability guard first (§7.7),
                               then add field. Guard is itself a break
                               if struct was used with ==; must be
                               done at v1.0.0 or major bump.

8. Is it a struct field removal?
   └─ YES → Deprecate and retain (§7.2).

9. Is it a struct field type change?
   └─ YES → Add new field, deprecate old (§7.8).

10. Is it a type removal?
    └─ YES → Deprecate and retain (§7.2).

11. Is it a package removal?
    └─ YES → Keep as deprecated forwarding stub (§7.11).
             If root-package symbols reference types from the
             removed package, retain the package as a minimal
             type-only stub (§7.14).

12. Is a symbol's signature mutating multiple times?
    └─ YES → Is the symbol experimental / no-op-safe?
             └─ YES → Remove-and-replace with stable signature (§7.13).
             └─ NO  → Chain of companion functions (§7.1) for each mutation.

13. None of the above?
    └─ Consult the oracle. Record the novel situation and the
       decision. Add a new entry to this playbook.

14. Has cumulative API debt exceeded the thresholds in §10.4?
    └─ YES → Execute the v2 escape hatch (§10). Release the
             coordinated pair: v2.0.0 (real impl) + v1.LAST
             (alias shim). v1 callers never break.
    └─ NO  → Continue absorbing changes with v1.x techniques.
```

---

## 9. v0.x Modules

Packages in v0.x modules (`stablerpc.io/grpc/resolver`,
`.../balancer`, `.../stats`, etc.) are exempt from the stability
rules above. For these modules:

- **Any incompatible change** is taken as-is from upstream grpc-go.
- The v0.x module's **minor version is bumped** for incompatible
  changes.
- The v0.x module's **patch version is bumped** for compatible changes.
- No compatibility shims, companion interfaces, or deprecation
  periods are required.

This is the honest signal: users who import v0.x modules know they
are accepting instability, and their `go.mod` files will enforce
minimum version constraints appropriately.

The boundary between v1.x and v0.x is the key design decision of the
stablerpc-go project. Getting it right means:
- Everything in v1.x is truly stable (gorelease-verified).
- Everything volatile is in v0.x (honestly labeled).
- Users who only import v1.x never experience breakage.

### 9.1 Unstable Development Packages (x-prefix convention)

When a symbol that lives in a stable package is known (with
hindsight) to eventually be removed by upstream, it should never
enter the stable API surface. Instead, it is **proactively
relocated** to an unstable development package using the x-prefix
naming convention borrowed from the OTel Collector:

```
stable_package/x<stable_package>/   →   v0.x module
```

The x-prefix package is always a **child** of the stable package it
feeds into. This makes the relationship clear: `xbalancer` is the
development/unstable companion to `balancer`. The lifecycle is:

1. **New feature appears upstream in root package.** With hindsight
   we know it will be removed. Instead of adding it to our v1.x
   root, we place it in the x-package from the start.

2. **Feature lives in x-package at v0.x.** Breaking changes are
   absorbed freely. Users who need it import the x-package and
   accept instability.

3. **Feature graduates to stable.** When a symbol reaches its final
   stable form, it moves from `x<pkg>` into `<pkg>`, breaking the
   x-package one last time (minor version bump).

4. **Feature is permanently removed.** Some symbols never graduate —
   they are deprecated API that lived too long upstream. The
   x-package provides them for backward compatibility consumers
   while the stable package stays clean.

### 9.2 Hindsight Relocation: Removing Symbols Before They Appear

The replay process gives us perfect hindsight: we know exactly which
symbols upstream will eventually remove or break. The principle:

> **If upstream removes a root-package symbol during the v1.x
> lifetime, that symbol should never enter our v1.x API surface.**

Instead of the traditional pattern (add symbol → deprecate → retain
compat stub → eventually remove = break), we relocate proactively:

| Upstream action | Traditional approach | Hindsight approach |
|---|---|---|
| Symbol added at v1.X, removed at v1.Y | Add to v1.x root, break at v1.Y | Place in x-package from v1.X |
| Symbol signature changes at v1.Y | Add compat wrapper in root | If experimental, relocate to x-package |
| Symbol moves to subpackage at v1.Y | Type alias in root | Define in destination from v1.X, alias from start |

### 9.3 Root-Package Symbol Retention (Iteration 9 Decision)

Earlier iterations planned to relocate removed symbols to v0.x
x-prefix modules (`xbalancer/`, `xnaming/`, `xgrpc/`). Iteration 9
replaced this with a simpler and more robust approach: **retain
removed symbols in the root package as deprecated no-op stubs.**

**Rationale for retain-over-relocate:**

1. **Simpler migration.** A user migrating from grpc-go to stablerpc-go
   does not need to learn about x-prefix modules. Their existing code
   compiles unchanged — deprecated symbols still exist at the same
   import path. The only change is the module path itself.

2. **No subpackage resolution problems.** Relocating symbols to
   x-prefix packages creates new import dependencies between the root
   package and v0.x subpackages. These dependencies must resolve
   correctly in both `go build` and `gorelease` contexts — and the
   GOPROXY bridge does not cover internal v0.x submodules.

3. **The symbols are small.** The retained types (Balancer, Address,
   BalancerConfig, etc.) are simple interfaces and structs. Their
   stub implementations are trivial (return nil, no-op). The API
   surface cost of keeping them is low.

4. **Consistent with the playbook's own rules.** §7.2 (Deprecate and
   Retain) says: "Deprecated symbols are never removed from the v1.x
   module." Retaining removed upstream symbols as deprecated stubs is
   a direct application of this rule.

**Retained symbols (by patch version):**

| Patch | Symbols | Original Removal |
|-------|---------|-----------------|
| `v1.30.0/grpclb_compat.go` | Balancer, Address, BalancerConfig, BalancerGetOptions, RoundRobin, NewGRPCLBBalancer, WithBalancer | v1.30.0: old balancer API |
| `v1.30.0/naming/naming.go` | naming.Resolver, naming.Watcher, naming.Update, naming.Operation | v1.30.0: naming package removed |
| `v1.46.0/dialoptions_removed_compat.go` | WithBalancerName, WithChannelzParentID (int64) | v1.46.0: balancer name + channelz |
| `v1.60.0/dialoptions_removed_compat.go` | WithServiceConfig (chan) | v1.60.0: channel-based config |
| `v1.66.0/sharedbufferpool_compat.go` | SharedBufferPool, NewSharedBufferPool, WithRecvBufferPool, RecvBufferPool | v1.66.0: replaced by mem.BufferPool |

All retained symbols follow the same pattern:
- Deprecated godoc comment with pointer to replacement
- No-op or nil-returning implementation
- Returns `EmptyDialOption{}` or `EmptyServerOption{}` for option constructors
- Types use the **original signature** from their introduction, not any
  intermediate mutation

### 9.3a v0.x Module Layout (Tier 2 Packages)

v0.x modules remain the correct approach for **entire subpackages**
that are historically unstable — these are packages with their own
import paths, not individual symbols in the root package:

| Package | v0.x Module | Why unstable |
|---------|------------|--------------|
| `resolver/` | `go.stablerpc.io/grpc/resolver` | 9+ years "experimental", 38+ interface breaks |
| `balancer/` | `go.stablerpc.io/grpc/balancer` | 9+ years "experimental", major API rewrites |
| `stats/` | `go.stablerpc.io/grpc/stats` | Interface changes, field removals |
| `channelz/` | `go.stablerpc.io/grpc/channelz` | Internal type exposure, proto coupling |
| `xds/` | `go.stablerpc.io/grpc/xds` | Large, complex, actively evolving |
| `orca/` | `go.stablerpc.io/grpc/orca` | Load reporting, proto coupling |

The distinction: **individual symbols** removed from the root package
are retained as deprecated stubs (§9.3). **Entire subpackages** with
chronic instability are placed in v0.x modules (§9.3a).

### 9.4 Signature Changes and Type Moves (remain in v1.x root)

Not all breaks are removals. Some symbols change signature but
persist. These stay in the stable root with compat fixes:

| Symbol | Change | Fix | Technique |
|---|---|---|---|
| `ServiceConfig` | Struct → sealed interface (v1.2.0+) | Fix E: struct-to-sealed-interface from v1.2.0 | §7.3 |
| `ServiceConfig.LBPolicy()` | Return type `Balancer` → `*string` (v1.8.0) | Pin signature at `*string` from v1.2.0 (returns nil at early versions) | §7.1a (hindsight naming) |
| `MethodConfig` | Type identity moved to `internal/serviceconfig` at v1.34.0 | DEFERRED: gorelease can't load internal packages from proxy | §7.11 |
| `PickFirstBalancerName` | `const` → `var` at v1.65.0 | Fix L: declare as `var` from v1.9.0 | §7.10 |
| `DialOption` | `func(*dialOptions)` → interface at v1.11.0 | Fix F: functype-to-interface from v1.0.5 | §7.3 |
| `ServerOption` | `func(*options)` → interface at v1.11.0 | Fix G: functype-to-interface from v1.0.5 | §7.3 |
| `WithChannelzParentID` | `int64` → `*Identifier` (v1.46.0) → `Identifier` (v1.63.0) | Fix Q: remove upstream, patch provides stable `int64` no-op | §7.2+§7.13 |
| `ChannelzMetric` | Return type package moved (v1.13.0), methods removed (v1.15.0) | Fix O: DEFERRED (requires channelz compat layer) | §7.11 |

**Decision rule:** Is the symbol eventually removed? → retain as
deprecated stub (§9.3). Does the symbol persist with a changed
signature? → keep in root, apply hindsight fix (this section).
Does the type move to a different package? → type-alias forwarding
(§7.11) if gorelease supports it, otherwise deferred.

---

## 10. The v2 Escape Hatch

Every technique in this playbook is designed to avoid a major version
bump. But the playbook must be honest about limits: if enough
accumulated API debt makes the v1.x shim layer untenable — too many
wrappers, too much indirection, performance cost — then a v2.0.0 is
the right move.

The key insight is that **a v2 need not be a catastrophe.** Go's
type alias mechanism (added in Go 1.9 specifically for this purpose)
enables the same coordinated upgrade that Rust's
[semver trick](https://github.com/dtolnay/semver-trick) provides.
The technique is a direct application of §7.11 Type-Alias Forwarding,
extended across a major version boundary.

### 10.1 The Coordinated Release

A v2 migration is a **release pair**, not a flag day:

1. Release `stablerpc.io/grpc/v2 v2.0.0` with the real (cleaned-up)
   implementation.
2. Simultaneously release `stablerpc.io/grpc v1.LAST.0` whose
   `go.mod` declares:

   ```
   require stablerpc.io/grpc/v2 v2.0.0
   ```

   and whose exported surface is entirely type aliases and thin
   forwarding functions:

   ```go
   // stablerpc.io/grpc v1.LAST.0
   package stablerpc

   import v2 "stablerpc.io/grpc/v2"

   // Type aliases — v1 and v2 types are identical at compile time.
   type ClientConn = v2.ClientConn
   type Server = v2.Server
   type DialOption = v2.DialOption
   type ServerOption = v2.ServerOption
   type CallOption = v2.CallOption
   type UnaryServerInterceptor = v2.UnaryServerInterceptor
   // ... every exported type

   // Forwarding functions — v1 callers transparently use v2.
   func Dial(target string, opts ...DialOption) (*ClientConn, error) {
       return v2.Dial(target, opts...)
   }

   func NewServer(opts ...ServerOption) *Server {
       return v2.NewServer(opts...)
   }

   // Constants and variables simply re-export.
   func Version() string { return v2.Version() }
   ```

### 10.2 Why This Works: One Implementation, No Diamond

Because `v1.ClientConn` is a **type alias** (not a new type), the
compiler treats `v1.ClientConn` and `v2.ClientConn` as the same
type. A function that accepts `*v2.ClientConn` will accept a
`*v1.ClientConn` without conversion. Interface satisfaction, type
assertions, and channel operations all work transparently.

Go's Minimum Version Selection (MVS) ensures there is exactly one
copy of the real implementation in any binary:

- A consumer on `v1.79.0` (pre-alias) sees the standalone v1 impl.
- A consumer on `v1.LAST.0` (alias release) transitively pulls in
  v2. There is one implementation: v2.
- A binary importing **both** `v1.LAST.0` and `v2.0.0` has one copy
  of v2. The v1 module contributes zero code — only aliases.

The ecosystem converges naturally: once any transitive dependency
requires `v1.LAST.0` or higher, MVS selects the alias version for
all consumers. No coordinated flag-day migration required.

### 10.3 Precedent: The Protobuf Migration

The Go protobuf ecosystem executed exactly this pattern:

- `google.golang.org/protobuf` v1.20.0 = the real (APIv2)
  implementation.
- `github.com/golang/protobuf` v1.4.0 = the alias shim, re-exporting
  APIv2 types. Its `go.mod` requires `google.golang.org/protobuf`.

Programs that import both module paths compile and link correctly.
There is one protobuf runtime. The old module path is a thin
forwarding layer. This is the largest successful application of the
Go semver trick to date.

### 10.4 When to Pull the Trigger

The decision tree (§8) handles every individual change with a v1.x
technique. The escape hatch is for cumulative pressure:

| Signal | Threshold |
|--------|-----------|
| Forwarding functions with lossy wrapping | >5 that lose information or panic |
| Performance overhead from shim indirection | Measurable in benchmarks |
| Consumer confusion from deprecated surface | >50% of public API is deprecated |
| Upstream grpc-go v2 release | Automatic trigger — upstream types change identity |

If any threshold is met, the playbook's answer is: release the pair,
make v1.LAST the alias shim, and let MVS do the rest. The v1
stability guarantee is preserved — `v1.LAST` is backward compatible
with all prior v1.x releases. Callers never break. They just
transparently start using v2 under the hood.

### 10.5 What Cannot Be Aliased

Type aliases cover types, but not all API surface elements:

- **Functions**: must be forwarding wrappers (thin, but real code).
- **Constants**: re-exported by value (`const X = v2.X`).
- **Variables**: re-exported by assignment (`var ErrX = v2.ErrX`).
  Note: if a consumer takes `&stablerpc.ErrX`, they get a different
  pointer than `&v2.ErrX`. In practice this is not an issue — error
  variables are compared by value (`errors.Is`), not pointer.
- **Methods on aliases**: type aliases inherit the method set of
  their target, so `v1.ClientConn` has all of `v2.ClientConn`'s
  methods automatically. No forwarding needed.

The v1.LAST module is therefore: type aliases + forwarding functions
+ re-exported constants/variables. It is small, auditable, and
generated mechanically.

---

## 11. Breaking Change Registry

A comprehensive record of every root-package incompatible change
in grpc-go's v1.x history, what stablerpc-go does about it, and
which playbook technique applies. This is the second key deliverable
of the project: a verified catalog proving the playbook is complete.

For subpackage breaks (resolver/, balancer/, stats/, etc.), see
CASE_STUDIES.md. Subpackages in v0.x modules absorb breaks as-is
per §9.

### Root-Package Breaks

Each entry records: the grpc-go transition, the symbols affected,
the category of break, the stablerpc-go fix, and the playbook
technique reference.

#### v1.0.5 → v1.2.0: ServiceConfig Introduced

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `ServiceConfig` (struct) | Will mutate across 10+ versions, fields added/removed/moved | Converted to sealed interface from v1.2.0 (Fix E). Struct becomes unexported `serviceConfigImpl`. | §7.3, §7.9 |
| `DialOption` (func type) | Will become interface at v1.11.0 | Converted to interface from v1.0.5 (Fix F). `funcDialOption` adapter wraps func literals. | §7.3 |
| `ServerOption` (func type) | Will become interface at v1.11.0 | Converted to interface from v1.0.5 (Fix G). `funcServerOption` adapter wraps func literals. | §7.3 |
| `Version` (const) | Value changes every release | Converted to `func Version() string` (Fix D). Return values aren't API surface. | §7.10 |
| `Stream` (interface) | Methods will be added | Sealed with `privateStream()` (Fix A). Embedding wrappers continue to work. | §7.3 |

**Hindsight applied:** These conversions happen at the earliest
version where the symbols exist, not when the break occurs. This is
the core Phase 1 technique: use knowledge of the future to pick the
stable form from the start.

#### v1.5.2: MethodConfig Field Types

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `MethodConfig.WaitForReady` | `bool` → `*bool` at v1.5.2 | Fields converted to pointer types from v1.5.2 (Fix H). `*bool`, `*time.Duration`, `*int`. | §7.8 |

#### v1.7.5 → v1.8.0: ServiceConfig.LB Type Change

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `ServiceConfig.LBPolicy()` | Return type `Balancer` → `*string` | Pin at `*string` from v1.2.0 (returns nil at early versions). The `Balancer` type is removed at v1.30.0; `*string` is the permanent form. | §7.1a |

#### v1.9.0: BalancerConfig.Dialer

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `BalancerConfig.Dialer` | Field added (non-comparable `func` type) | Add `Dialer` field from v1.9.0 (Fix H2). Struct was already non-comparable from `DialCreds`. | §7.6 |

#### v1.9.0: PickFirstBalancerName

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `PickFirstBalancerName` | `const` → `var` at v1.65.0 | Declared as `var` from v1.9.0 (Fix L). | §7.10 |

#### v1.12.2 → v1.13.0: ChannelzMetric Package Move

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `(*ClientConn).ChannelzMetric()` | Return type moved from `channelz.ChannelInternalMetric` to `internal/channelz.ChannelInternalMetric` | **DEFERRED** (Fix O). Requires channelz compatibility layer. | §7.11 |
| `(*Server).ChannelzMetric()` | Same package move | **DEFERRED** (Fix O). | §7.11 |

**Why deferred:** `ClientConn` implements `channelz.Channel` interface
which requires `ChannelzMetric()`. Removing the method breaks the
interface contract. Fixing requires a type-alias bridge between
`channelz/` and `internal/channelz/` packages — feasible but complex.

#### v1.14.0 → v1.15.0: ChannelzMetric/RegisterChannelz Removed

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `(*ClientConn).ChannelzMetric()` | Removed | **DEFERRED** (Fix O). Same channelz compat issue. | §7.2 |
| `(*Server).ChannelzMetric()` | Removed | **DEFERRED** (Fix O). | §7.2 |
| `RegisterChannelz()` | Removed (3-version lifespan) | Removed from source with hindsight (Fix P). Never enters stable API. | §9.2 |

#### v1.29.1 → v1.30.0: Mass Symbol Removal (Score 5)

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `Address` (struct) | Removed | Retained as deprecated stub in `grpclb_compat.go` | §7.2 |
| `Balancer` (interface) | Removed | Retained as deprecated stub | §7.2 |
| `BalancerConfig` (struct) | Removed | Retained as deprecated stub | §7.2 |
| `BalancerGetOptions` (struct) | Removed | Retained as deprecated stub | §7.2 |
| `RoundRobin(naming.Resolver)` | Removed | Retained as deprecated no-op returning nil | §7.2 |
| `NewGRPCLBBalancer(naming.Resolver)` | Removed | Retained as deprecated no-op returning nil | §7.2 |
| `WithBalancer(Balancer)` | Removed | Retained as deprecated no-op returning `EmptyDialOption{}` | §7.2 |
| `naming` (package) | Removed | Retained as deprecated type-only stub (§7.14) | §7.14 |

**Design note:** These symbols reference the `naming.Resolver` type
from the removed `naming/` package. The naming package is retained
as a minimal stub providing only type definitions (§7.14), not
implementations.

#### v1.33.3 → v1.34.0: MethodConfig Type Identity

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `MethodConfig` | Type identity changed (became alias to `internal/serviceconfig.MethodConfig`) | **DEFERRED** (Fix R). gorelease cannot load internal packages from proxy. | §7.11 |

**Why deferred:** The struct has unexported fields (`retryPolicy`
at v1.14.0+) that prevent compilation when filtered out. gorelease
returns "no metadata" for internal packages served from GOPROXY.
Potential future fix: keep the struct definition in root and never
alias it, accepting the type-identity divergence from upstream.

#### v1.45.0 → v1.46.0: WithBalancerName and WithChannelzParentID

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `WithBalancerName` | Removed | Retained as deprecated no-op in `dialoptions_removed_compat.go` | §7.2 |
| `WithChannelzParentID` | Signature: `int64` → `*channelz.Identifier` | Remove upstream definition, patch provides stable `int64` no-op (Fix Q) | §7.13 |

#### v1.59.0 → v1.60.0: WithServiceConfig Removed

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `WithServiceConfig(<-chan ServiceConfig)` | Removed | Retained as deprecated no-op in `dialoptions_removed_compat.go` | §7.2 |

#### v1.62.2 → v1.63.0: WithChannelzParentID (Again)

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `WithChannelzParentID` | Signature: `*channelz.Identifier` → `channelz.Identifier` (second mutation) | Already handled by Fix Q (patch with stable `int64` signature) | §7.13 |
| `ServiceConfig.LB` | Field removed from struct | Already handled (ServiceConfig is sealed interface since v1.2.0; LBPolicy() returns nil per §7.1a) | §7.3 |

#### v1.65.1 → v1.66.0: SharedBufferPool API Removed

| Symbol | Break | Fix | Technique |
|--------|-------|-----|-----------|
| `SharedBufferPool` (interface) | Removed | Retained as deprecated stub in `sharedbufferpool_compat.go` | §7.2 |
| `NewSharedBufferPool()` | Removed | Retained as deprecated stub returning minimal impl | §7.2 |
| `WithRecvBufferPool(SharedBufferPool)` | Removed | Retained as deprecated no-op | §7.2 |
| `RecvBufferPool(SharedBufferPool)` | Removed | Retained as deprecated no-op | §7.2 |

### Summary: Technique Coverage

| Technique | Times Applied | Root Symbols |
|-----------|:------------:|:------------:|
| §7.2 Deprecate and retain | 15 | Address, Balancer, BalancerConfig, BalancerGetOptions, RoundRobin, NewGRPCLBBalancer, WithBalancer, WithBalancerName, WithServiceConfig, SharedBufferPool, NewSharedBufferPool, WithRecvBufferPool, RecvBufferPool, ChannelzMetric×2 |
| §7.3 Sealed interface extension | 5 | ServiceConfig, DialOption, ServerOption, Stream, ServiceConfig.LB |
| §7.10 Const-to-func/var | 2 | Version, PickFirstBalancerName |
| §7.1a Hindsight naming | 1 | ServiceConfig.LBPolicy() |
| §7.8 Field type migration | 1 | MethodConfig fields |
| §7.13 Remove-and-replace | 1 | WithChannelzParentID |
| §7.14 Subpackage retention | 1 | naming/ |
| §9.2 Hindsight removal | 1 | RegisterChannelz |
| §7.11 Type-alias forwarding | 2 (deferred) | ChannelzMetric, MethodConfig |

**Completeness claim:** Every root-package break in grpc-go's v1.x
history (v1.0.5 through v1.79.1) is addressed by one of the playbook's
14 techniques. The two deferred items (§7.11 applications) are
blocked by gorelease tooling limitations, not playbook gaps. The
playbook is complete for the domain of Go API stabilization.

---

## Appendix A: Structs Known to Lose Comparability

From the SCORED_REPORT, these grpc-go structs lost comparability
during the v1.x lifetime. All should receive `doNotCompare` at
stablerpc-go v1.0.0:

| Struct | Version Lost | Cause |
|--------|-------------|-------|
| `balancer.DoneInfo` | v1.16.0 | Added `Trailer metadata.MD` |
| `balancer.PickOptions` | v1.16.0 | Added `Header metadata.MD` |
| `resolver.Address` | ~v1.20.0 | Added `Metadata interface{}` |
| Various `channelz` types | v1.53.0 | Proto migration |
| `stats.InPayload` | v1.66.0 | Field changes |

**Note:** `resolver.Address` and `balancer.*` types are in v0.x
modules and don't need the guard for stablerpc-go purposes. But
if any Tier 1 structs have comparable risk, they should be guarded
preemptively.

---

## Appendix B: Interface Evolution History

Key interfaces and their breakage history, informing the choice of
sealed vs. open and the appropriate evolution technique:

| Interface | Package | Tier | Times Broken | Technique |
|-----------|---------|------|-------------|-----------|
| `balancer.Balancer` | balancer | v0.x | 5+ | N/A (v0.x) |
| `balancer.SubConn` | balancer | v0.x | 3+ | N/A (v0.x) |
| `balancer.Picker` | balancer | v0.x | 2 (full rewrite) | N/A (v0.x) |
| `resolver.ClientConn` | resolver | v0.x | 3+ | N/A (v0.x) |
| `resolver.Builder` | resolver | v0.x | 2+ | N/A (v0.x) |
| `stats.Handler` | stats | v0.x | 2+ | N/A (v0.x) |
| `credentials.TransportCredentials` | credentials | v1.x | ~1 | Companion interface |
| `encoding.Codec` | encoding | v1.x | ~1 | Companion interface |
| `grpclog.Logger` | grpclog | v1.x | 1 (replaced by LoggerV2) | Already done upstream |

---

*This playbook is a living document. New entries are added whenever
the oracle encounters a situation not covered above. Each addition
is tagged with the grpc-go version that prompted it and the
stabilization pass in which it was discovered.*

