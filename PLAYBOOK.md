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

| I have a … | Upstream wants to … | Technique |
|---|---|---|
| Open interface `I` with method `M` | Add method `N` to `I` | **Companion interface.** Define `I2` with method `N`. Consumers type-assert `I` to `I2` at runtime. Old implementations continue to work — they just don't satisfy `I2`. See [§7.4](#74-companion-interface). |
| Open interface `I` with method `M` | Add method `N` to `I` (and all implementations *must* have it) | **Embedded no-op base.** Add an `embedded.I` type that provides a no-op `N`. Existing implementations that embed the base type automatically gain `N`. See [§7.5](#75-embedded-no-op-base). |
| Open interface `I` with method `M` | Change `M`'s signature | **Companion interface** `I2` with `MV2(newSig)`. Consumers try `I2` first, fall back to `I`. See [§7.4](#74-companion-interface). |
| Open interface `I` with method `M` | Remove `M` from `I` | **Never remove from an open interface.** Keep `M`. If upstream removed it, we diverge. Mark `M` as `// Deprecated:` but retain it. |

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

### Key Principle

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

12. None of the above?
    └─ Consult the oracle. Record the novel situation and the
       decision. Add a new entry to this playbook.

13. Has cumulative API debt exceeded the thresholds in §10.4?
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

### 9.3 Current v0.x Module Layout

Determined by analysis of the 7 root-package breaks found in
iteration 2 (see ITERATIONS.md):

| Module | Symbols | Why unstable |
|---|---|---|
| `balancer/xbalancer/` | Balancer, Address, BalancerConfig, BalancerGetOptions, RoundRobin, WithBalancer, WithBalancerName, NewGRPCLBBalancer | Old balancer API, permanently removed at v1.30.0/v1.46.0. Replaced by `balancer.Balancer`. |
| `naming/xnaming/` | AddressType, Backend, GRPCLB, AddrMetadataGRPCLB | Naming-adjacent types, permanently removed at v1.30.0. Replaced by `resolver/`. |
| `xgrpc/` | WithServiceConfig (channel-based), WithChannelzParentID, SharedBufferPool, NewSharedBufferPool, RecvBufferPool, WithRecvBufferPool | Root-package orphans with no natural parent. Each has a stable replacement elsewhere. |

**Naming rule:** The x-prefix package name is `x` + the stable
parent package name. For root-package orphans that have no natural
parent, the blanket `xgrpc/` module is used.

### 9.4 Signature Changes (remain in v1.x root)

Not all breaks are removals. Some symbols change signature but
persist. These stay in the stable root with compat fixes:

| Symbol | Change | Fix |
|---|---|---|
| `MethodConfig` | Type identity moved to `internal/serviceconfig` at v1.34.0 | Define in `internal/serviceconfig` from v1.2.0, type alias in root from start |
| `PickFirstBalancerName` | `const` → `var` at v1.65.0 | Declare as `var` from v1.9.0 (Fix L) |

The decision tree: **Is the symbol marked Experimental or eventually
removed?** → relocate to x-package. **Does the symbol persist with
a changed signature?** → keep in root, apply hindsight fix.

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
