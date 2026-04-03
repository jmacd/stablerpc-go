# Stability Fixes: grpc-go → stablerpc-go

Complete catalog of every modification applied during the convergence replay
to transform each grpc-go release (v1.0.5 → v1.79.1) into a
gorelease-compatible stablerpc-go release. Organized by category.

**Result**: 0 incompatible changes across 151 gorelease-verified v1.x transitions.

---

## Table of Contents

1. [Overview](#overview)
2. [Fix Categories](#fix-categories)
3. [Category 1: Type System Transformations](#category-1-type-system-transformations)
4. [Category 2: Symbol Retention (Deprecated APIs)](#category-2-symbol-retention-deprecated-apis)
5. [Category 3: Interface Evolution](#category-3-interface-evolution)
6. [Category 4: Struct Field Stability](#category-4-struct-field-stability)
7. [Category 5: Type Identity Preservation](#category-5-type-identity-preservation)
8. [Category 6: Comparability Guards](#category-6-comparability-guards)
9. [Category 7: Experimental API Removal](#category-7-experimental-api-removal)
10. [Category 8: v0.x Graduation](#category-8-v0x-graduation)
11. [Patch File Index](#patch-file-index)
12. [Version-by-Version Patch Map](#version-by-version-patch-map)

---

## Overview

### Two Mechanisms

1. **Stability fixes** (`instructions/stability-fixes.yaml`): AST-based
   transformations applied at every version transition. Conditional — each
   fix checks whether the source contains the pattern it needs to transform.

2. **Compatibility patches** (`patches/vX.Y.Z/`): Go source files copied
   into the output at a specific version. Provide deprecated wrappers,
   type aliases, sealed interface definitions, and retained symbols.

### Design Principles

| Principle | Description |
|---|---|
| Nothing removed | APIs are deprecated, never deleted |
| Functions over embedding | Functional options can be deprecated; embedded fields cannot |
| Sealed interfaces | Unexported methods prevent external implementation |
| Hindsight design | Apply the final API shape from the start |
| Interfaces at boundaries | API surface uses interfaces, not concrete types |

---

## Fix Categories

| Category | Count | Technique |
|---|---|---|
| Type system transformations | 5 | func→interface, const→func/var, struct→interface |
| Symbol retention | 20+ | Deprecated wrappers, forwarding functions, type aliases |
| Interface evolution | 3 | Sealed interfaces, embedded no-op bases |
| Struct field stability | 10+ | Field retention, comparability guards |
| Type identity preservation | 2 | Shared internal packages, relocate-type |
| Comparability guards | 5 | `_ [0]func()` sentinel fields |
| Experimental API removal | 3 | remove-method, remove-func |
| v0.x graduation | 7 pkgs | Pre-graduation breaks excluded |

---

## Category 1: Type System Transformations

These fixes apply the final type shape from the first version, so transitions
that changed the type upstream become invisible.

### Fix D: `Version` const → func

- **Problem**: `const Version = "X.Y.Z"` changes value every release. Consumers
  using it in const expressions see a breaking change at every transition.
- **Fix**: Convert to `func Version() string` from v1.0.5.
- **Mechanism**: `const-to-func` AST action
- **Files affected**: `rpc_util.go`, `version.go`
- **Dependent fixups**: `"grpc-go/" + Version` → `"grpc-go/" + Version()`,
  `const grpcUA =` → `var grpcUA =`
- **Subpackage fix (Fix M)**: AST-based `rewrite-value-to-call` rewrites
  `grpc.Version` value references to `grpc.Version()` in all subpackages.

### Fix F: `DialOption` func → interface

- **Problem**: `type DialOption func(*dialOptions)` at v1.0.5.
  grpc-go converts to interface at v1.14.0 — breaking change.
- **Fix**: Convert to interface from v1.0.5 (hindsight design).
- **Mechanism**: `functype-to-interface` AST action
- **Result**: Defines `DialOption` interface with `apply(*dialOptions)`,
  `funcDialOption` adapter, `newFuncDialOption` constructor, `EmptyDialOption`.
- **Call-site rewrites**: `opt(&cc.dopts)` → `opt.apply(&cc.dopts)`

### Fix G: `ServerOption` func → interface

- **Problem**: `type ServerOption func(*options)` at v1.0.5.
  grpc-go converts to interface at v1.21.0.
- **Fix**: Convert to interface from v1.0.5 (same pattern as Fix F).
- **Mechanism**: `functype-to-interface` AST action
- **Result**: `ServerOption` interface with `apply(*options)`,
  `funcServerOption` adapter, `newFuncServerOption`, `EmptyServerOption`.

### Fix E: `ServiceConfig` struct → sealed interface

- **Problem**: `ServiceConfig` struct changes fields across versions
  (LB type changes, Methods key format changes, fields added/removed).
- **Fix**: Convert struct to sealed interface from v1.2.0. The struct
  becomes `serviceConfigImpl` (unexported implementation).
- **Mechanism**: `struct-to-sealed-interface` AST action + patch files
- **Interface methods**: `Methods() map[string]MethodConfig`, `LBPolicy() *string`
- **Patches**: Version-specific `serviceconfig_compat.go` at v1.2.0, v1.8.0,
  v1.22.0, v1.25.0, v1.63.0 (each adds `serviceconfig.Config` embedding
  or adjusts `LBPolicy()` behavior as upstream evolves)
- **Text fixups**: 20+ field access rewrites (`sc.LB` → `sc.lbPolicy`,
  `sc.Methods[` → `sc.methods[`, etc.)

### Fix L: `PickFirstBalancerName` const → var

- **Problem**: Upstream changes from `const` to `var` at v1.65.0.
- **Fix**: Make it `var` from introduction.
- **Mechanism**: `const-to-var` AST action
- **Subpackage fix (Fix N)**: `const-to-var-in-file` converts the
  `pickFirstName` const block in `balancer/grpclb/grpclb_config.go`.

### Fix H: `MethodConfig` pointer fields

- **Problem**: Fields change from value types to pointer types at v1.4.0:
  `WaitForReady bool` → `*bool`, `Timeout time.Duration` → `*time.Duration`,
  `MaxReqSize uint32` → `*int`, `MaxRespSize uint32` → `*int`.
- **Fix**: Apply pointer types from v1.3.0.
- **Mechanism**: `text-fixups`
- **Access pattern rewrites**: `!mc.WaitForReady` →
  `!(mc.WaitForReady != nil && *mc.WaitForReady)`, etc.

### Fix H2: `BalancerConfig.Dialer` field

- **Problem**: `BalancerConfig` gains a `func` field at v1.4.0, changing
  comparability.
- **Fix**: Add the field from introduction.
- **Mechanism**: `add-field` AST action

---

## Category 2: Symbol Retention (Deprecated APIs)

Every symbol that was removed upstream is retained as a deprecated
wrapper. These compile, work (where possible), and serve as `//go:fix inline`
targets for user migration.

### Root Package (`grpc`)

| Symbol | Introduced | Removed | Patch | Behavior |
|---|---|---|---|---|
| `WithBalancer(b)` | v1.0.5 | v1.30.0 | `v1.30.0/grpclb_compat.go` | Detects `roundRobinBalancer`/`grpclbBalancer`, forwards to `WithDefaultServiceConfig` |
| `WithBalancerBuilder(b)` | v1.8.0 | v1.14.0→v1.30.0 | `v1.14.0/balancer_removed_compat.go` | No-op (`EmptyDialOption{}`) |
| `WithBalancerName(name)` | v1.8.0 | v1.46.0 | `v1.46.0/dialoptions_removed_compat.go` | Forwards to `WithDefaultServiceConfig(JSON)` |
| `WithServiceConfig(ch)` | v1.0.5 | v1.60.0 | `v1.60.0/dialoptions_removed_compat.go` | No-op (`EmptyDialOption{}`) |
| `WithChannelzParentID(id)` | v1.12.0 | v1.46.0 | `v1.46.0/dialoptions_removed_compat.go` | No-op, stable `int64` signature |
| `WithResolverUserOptions(o)` | v1.0.5 | v1.10.0 | `v1.10.0/resolver_removed_compat.go` | No-op |
| `WithWaitForHandshake()` | v1.11.0 | v1.23.0 | `v1.23.0/waitforhandshake_compat.go` | No-op (default behavior) |
| `RoundRobin(r)` | v1.0.5 | v1.30.0 | `v1.30.0/grpclb_compat.go` | Returns marker struct |
| `NewGRPCLBBalancer(r)` | v1.0.5 | v1.9.0→v1.30.0 | `v1.9.0/balancer_removed_compat.go` | Returns nil / marker struct |
| `NewLBBuilderWithFallbackTimeout(d)` | v1.11.0 | v1.13.0 | `v1.13.0/grpclb_removed_compat.go` | Returns nil |
| `Balancer` interface | v1.0.5 | v1.30.0 | `v1.30.0/grpclb_compat.go` | Full type definition retained |
| `Address` struct | v1.0.5 | v1.30.0 | `v1.30.0/grpclb_compat.go` | Retained with `Addr`/`Metadata` |
| `AddressType` type | v1.6.0 | v1.30.0 | `v1.30.0/grpclb_compat.go` | Retained with `Backend`/`GRPCLB` consts |
| `BalancerConfig` struct | v1.0.5 | v1.30.0 | `v1.30.0/grpclb_compat.go` | Retained |
| `BalancerGetOptions` struct | v1.0.5 | v1.30.0 | `v1.30.0/grpclb_compat.go` | Retained |
| `AddrMetadataGRPCLB` struct | v1.6.0 | v1.30.0 | `v1.30.0/grpclb_compat.go` | Retained |
| `ConnectivityState` type | v1.0.5 | v1.5.2 | `v1.5.2/connectivity_compat.go` | Re-exported from `connectivity` package |
| `SupportPackageIsVersion3` | varies | varies | stability-fixes.yaml (Fix C) | `retain-const`, value `true` |
| `SharedBufferPool` interface | v1.56.0 | v1.66.0 | `v1.66.0/sharedbufferpool_compat.go` | Full adapter to/from `mem.BufferPool` |
| `NewSharedBufferPool()` | v1.56.0 | v1.66.0 | `v1.66.0/sharedbufferpool_compat.go` | Wraps `mem.DefaultBufferPool()` |
| `WithRecvBufferPool(p)` | v1.56.0 | v1.66.0 | `v1.66.0/sharedbufferpool_compat.go` | Forwards via `mem.BufferPool` adapter |
| `RecvBufferPool(p)` | v1.56.0 | v1.66.0 | `v1.66.0/sharedbufferpool_compat.go` | Forwards via `mem.BufferPool` adapter |

### `naming` Package

| Symbol | Removed | Patch | Behavior |
|---|---|---|---|
| `Resolver` interface | v1.30.0 | `v1.30.0/naming/naming.go` | Full package retained |
| `Watcher` interface | v1.30.0 | `v1.30.0/naming/naming.go` | Full package retained |
| `Operation` type + consts | v1.30.0 | `v1.30.0/naming/naming.go` | `Add`, `Delete` retained |
| `Update` struct | v1.30.0 | `v1.30.0/naming/naming.go` | Retained |

### `metadata` Package

| Symbol | Removed | Patch | Behavior |
|---|---|---|---|
| `NewContext(ctx, md)` | v1.6.0 | `v1.6.0/metadata/metadata_compat.go` | Forwards to `NewOutgoingContext` |
| `FromContext(ctx)` | v1.6.0 | `v1.6.0/metadata/metadata_compat.go` | Forwards to `FromIncomingContext` |
| `FromOutgoingContextRaw(ctx)` | v1.61.0 | `v1.61.0/metadata/metadata_compat.go` | Accesses raw MD context |
| `MD.String()` method | v1.64.1 | `v1.64.1/metadata/metadata_compat.go` | Human-readable format |

### `stats` Package

| Symbol | Removed | Patch | Behavior |
|---|---|---|---|
| `HandleRPC`, `RegisterRPCHandler` | v1.2.0 | `v1.2.0/stats/stats_compat.go` | Working global handler impl |
| `HandleConn`, `RegisterConnHandler` | v1.2.0 | `v1.2.0/stats/stats_compat.go` | Working global handler impl |
| `TagConn`, `RegisterConnTagger` | v1.2.0 | `v1.2.0/stats/stats_compat.go` | Working global tagger impl |
| `TagRPC`, `RegisterRPCTagger` | v1.2.0 | `v1.2.0/stats/stats_compat.go` | Working global tagger impl |
| `Start`, `Stop`, `On` | v1.2.0 | `v1.2.0/stats/stats_compat.go` | Atomic flag |
| `SetIncomingTags`, `OutgoingTags` | v1.69.0 | `v1.69.0/stats/stats_compat.go` | Context-based census stubs |
| `SetIncomingTrace`, `OutgoingTrace` | v1.69.0 | `v1.69.0/stats/stats_compat.go` | Context-based census stubs |

### `balancer` Package

| Symbol | Removed | Patch | Behavior |
|---|---|---|---|
| `V2Balancer` type alias | v1.31.0 | `v1.31.0/balancer/balancer_v2_compat.go` | `= Balancer` |
| `V2Picker` type alias | v1.31.0 | `v1.31.0/balancer/balancer_v2_compat.go` | `= Picker` |
| `PickOptions` type alias | v1.27.0 | `v1.27.0/balancer/balancer_compat.go` | `= PickInfo` |
| `BaseBalancer` struct | v1.30.0 | `v1.30.0/balancer/balancer_base.go` | Default `ExitIdle()` no-op |

### `balancer/base` Package

| Symbol | Removed | Patch | Behavior |
|---|---|---|---|
| `NewBalancerBuilderV2` | v1.31.0 | `v1.31.0/balancer/base/base_v2_compat.go` | `= NewBalancerBuilder` |
| `V2PickerBuilder` type alias | v1.31.0 | `v1.31.0/balancer/base/base_v2_compat.go` | `= PickerBuilder` |

### `resolver` Package

| Symbol | Removed | Patch | Behavior |
|---|---|---|---|
| `BuildOption` type alias | v1.27.0→v1.58.0 | `v1.27.0/resolver/resolver_compat.go` | `= BuildOptions` |
| `ResolveNowOption` type alias | v1.27.0→v1.58.0 | `v1.27.0/resolver/resolver_compat.go` | `= ResolveNowOptions` |
| `AddressType` type + consts | v1.58.0 | `v1.58.0/resolver/resolver_compat.go` | `Backend`, `GRPCLB` |
| `UnregisterForTesting(scheme)` | v1.58.0 | `v1.58.0/resolver/resolver_compat.go` | No-op |

### `credentials` Package

| Symbol | Renamed/Removed | Patch | Behavior |
|---|---|---|---|
| `Invalid` const | Renamed to `InvalidSecurityLevel` | `v1.34.0/credentials/credentials_compat.go` | `= InvalidSecurityLevel` |
| `TLSInfo.GetChannelzSecurityValue()` | Renamed to `GetSecurityValue` | `v1.17.0/credentials/credentials_compat.go` | Forwards to `GetSecurityValue()` |

### `connectivity` Package

| Symbol | Removed | Patch | Behavior |
|---|---|---|---|
| `Reporter` interface | v1.33.1 | `v1.33.1/connectivity/connectivity_compat.go` | Retained |

### Internal Compatibility

| Symbol | Context | Patch | Behavior |
|---|---|---|---|
| `ccResolverWrapper.NewServiceConfig` | Removed at v1.60.0 | `v1.60.0/resolver_newserviceconfig_compat.go` | No-op stub |
| `resolver.ClientConn.NewServiceConfig` | Removed at v1.60.0 | stability-fixes.yaml | Interface method re-added + stub impls |
| `resolver.ClientConn.NewAddress` | Removed at v1.60.0 | stability-fixes.yaml | Handled by resolver v0.x graduation |

---

## Category 3: Interface Evolution

### Fix A: Seal the `Stream` interface

- **Problem**: `ClientStream`/`ServerStream` embed `Stream`. When `Stream`
  gains methods, all implementors break.
- **Fix**: Add unexported `privateStream()` to `Stream` + all implementors.
- **Mechanism**: `seal-interface` AST action
- **Condition**: Only when `ClientStream` still embeds `Stream`
- **Effect**: External implementations can't exist; method additions are compatible.

### SubConn/ClientConn Sealing (Post v1.31.0)

- **Problem**: `balancer.SubConn` and `balancer.ClientConn` gain methods
  across many versions (v1.37.0, v1.51.0, v1.58.0, v1.69.0, v1.71.0).
- **Fix**: Seal via `internal/balancerseal` package embedding. Uses Go's
  `internal/` visibility rule — external packages can't import the seal types.
- **Patch**: `v1.30.0/internal/balancerseal/seal.go`
- **Seal interfaces**: `balancerseal.SubConn`, `balancerseal.ClientConn`
- **Seal implementations**: `balancerseal.SubConnImpl`, `balancerseal.ClientConnImpl`
- **Embeds added to**: `acBalancerWrapper`, `ccBalancerWrapper`,
  `gracefulswitch.balancerWrapper`, `xds/cds.ccWrapper`

### Fix T: `Balancer` Interface + `ExitIdle`

- **Problem**: `Balancer` is user-implemented (open interface). `ExitIdle()`
  added at v1.74.0 breaks all custom balancers.
- **Fix**: Embedded no-op base pattern (PLAYBOOK §7.5). `BaseBalancer`
  provides `ExitIdle()` default. All implementations embed it.
- **Patch**: `v1.30.0/balancer/balancer_base.go`
- **Embeds**: Added to `baseBalancer`, `pickfirstBalancer`, `lbBalancer`,
  `rlsBalancer`, `orcab`
- **Note**: The Balancer interface already has its final method set from
  introduction via hindsight application of V2Balancer methods. The
  `HandleSubConnStateChange`/`HandleResolvedAddrs` methods are never
  exposed (superseded from day one).

---

## Category 4: Struct Field Stability

### Retained Fields (removed upstream, kept in stablerpc-go)

| Struct | Field | Removed At | Mechanism |
|---|---|---|---|
| `stats.OutHeader` | `WireLength int` | v1.7.0 | `not_struct_field` conditional text-fixup |
| `stats.InPayload` | `Data []byte` | v1.66.0 | `not_struct_field` conditional text-fixup |
| `stats.OutPayload` | `Data []byte` | v1.66.0 | `not_struct_field` conditional text-fixup |
| `resolver.BuildOption(s)` | `UserOptions interface{}` | v1.10.0 | `not_struct_field` conditional text-fixup |
| `resolver.Target` | `Scheme string` | v1.57.0 | `not_struct_field` conditional text-fixup |
| `resolver.Target` | `Authority string` | v1.57.0 | `not_struct_field` conditional text-fixup |
| `resolver.Address` | `Type AddressType` | v1.58.0 | `not_struct_field` conditional text-fixup |
| `balancer.PickResult` | `Metatada metadata.MD` | v1.56.0 (typo renamed to `Metadata`) | `not_struct_field` conditional text-fixup |
| `balancer.BuildOptions` | `ChannelzParentID *channelz.Identifier` | v1.63.0 | Conditional on `ChannelzParent` presence |
| `balancer.BuildOptions` | `MetricsRecorder estats.MetricsRecorder` | v1.71.0 | Conditional on `MetricsRecorder()` method |

---

## Category 5: Type Identity Preservation

### Fix R: `MethodConfig` type identity

- **Problem**: `MethodConfig` struct lives in root package (v1.0.5–v1.33.x),
  then moves to `internal/serviceconfig` at v1.34.0 with a type alias.
  The type identity changes — code passing `grpc.MethodConfig` to internal
  functions breaks.
- **Fix**: Define `MethodConfig` in shared `internal/methodconfig` package
  from introduction. Root package and `internal/serviceconfig` both alias it.
- **Patches**:
  - `v1.2.0/internal/methodconfig/methodconfig.go` — shared type (early fields)
  - `v1.14.0/internal/methodconfig/methodconfig.go` — shared type (with `RetryPolicy`)
  - `v1.2.0/methodconfig_alias.go` — root alias
  - `v1.14.0/methodconfig_alias.go` — root alias (with `RetryPolicy`)
  - `v1.34.0/internal/serviceconfig/mc_alias.go` — internal alias
- **AST actions**: `remove-type` (MethodConfig from root), text-fixups
  (retryPolicy → RetryPolicy field name rewrite)

### Fix W: `status.Status` type identity

- **Problem**: `status.Status` struct defined in `status/status.go` pre-v1.29.0,
  then moved to `internal/status` at v1.29.0. Type identity changes.
- **Fix**: Relocate to `internal/statusimpl` package. Both `status/` and
  `internal/status/` alias it.
- **Mechanism**: `relocate-type` AST action
- **Steps**:
  1. Move `Status` + methods to `internal/statusimpl/status_impl.go`
  2. Rewrite `status/status.go` alias to `statusimpl.Status`
  3. Rewrite `internal/status/status.go` similarly
  4. Build-tag out pre-v1.29 `status/go16.go`/`go17.go` variants

---

## Category 6: Comparability Guards

Structs that gain non-comparable fields in later versions must be
non-comparable from introduction to prevent `"old is comparable, new is not"`
breaks. Fix: add `_ [0]func()` sentinel field.

| Struct | Package | Gains non-comparable field at |
|---|---|---|
| `DoneInfo` | `balancer` | Various |
| `PickOptions` | `balancer` | Various |
| `NewSubConnOptions` | `balancer` | Various |
| `InHeader` | `stats` | Various |
| `InTrailer` | `stats` | Various |
| `OutHeader` | `stats` | Various |
| `OutTrailer` | `stats` | Various |
| `BuildOption(s)` | `resolver` | Various |
| `HealthCheckRequest` | `health/grpc_health_v1` | Proto regeneration |
| `HealthCheckResponse` | `health/grpc_health_v1` | Proto regeneration |

---

## Category 7: Experimental API Removal

Short-lived experimental APIs removed entirely (not retained) because they
can't be made compatible — their types changed packages or signatures were
fundamentally incompatible.

### Fix O: `ChannelzMetric` method removal

- **Problem**: `ClientConn.ChannelzMetric()` and `Server.ChannelzMetric()`
  exist v1.12.0–v1.14.0. Return type changes package path at v1.13.0
  (`channelz.ChannelInternalMetric` → `internal/channelz.ChannelInternalMetric`).
- **Fix**: Remove public method, add private `channelzMetric()` + adapter.
- **Mechanism**: `remove-method` AST action
- **Patches**: `v1.12.0/channelz_adapter.go`, `v1.13.0/channelz_adapter.go`
  (different import paths), `v1.15.0/channelz_adapter.go` (empty — grpc-go
  provides its own adapters)
- **Registration rewrites**: `RegisterChannel(cc,` → `RegisterChannel(&channelzChannel{cc},`

### Fix P: `RegisterChannelz` removal

- **Problem**: Top-level function, 3-version lifespan (v1.12.0–v1.14.0).
- **Fix**: Remove with `remove-func` AST action.

### Fix Q: `WithChannelzParentID` signature stabilization

- **Problem**: Signature changed twice: `int64` → `*channelz.Identifier` (v1.46.0)
  → `channelz.Identifier` (v1.63.0).
- **Fix**: Remove upstream definition, provide stable `int64` no-op wrapper in patch.
- **Mechanism**: `remove-func` AST action + patch at v1.46.0/v1.60.0
- **Fix S**: Remove `WithChannelzParentID` call from grpclb subpackage
  (type mismatch with stable int64 signature; call was a no-op anyway).

---

## Category 8: v0.x Graduation

Packages genuinely experimental before a specific version are classified
as v0.x. Pre-graduation breaks don't count toward the v1.x stability target.

| Package | Graduation Version | Rationale |
|---|---|---|
| `balancer` | v1.47.0 | ChannelzParentID type change settles |
| `grpclog` | v1.32.0 | LoggerV2 stable after DepthLoggerV2 embedding |
| `reflection` | v1.39.0 | Register signature stabilizes |
| `resolver` | v1.54.0 | Target.Endpoint field→method settles |
| `credentials` | v1.65.0 | Experimental APIs + proto type changes settle |
| `health/grpc_health_v1` | v1.67.0 | Proto generics migration completes |
| `health` | v1.67.0 | Server.Watch signature stabilizes |

**Post-graduation**: All the fixes in this document apply. After graduation,
the package is v1.x and gorelease must show zero incompatible changes.

---

## Patch File Index

Complete listing of all 44 patch files with descriptions.

### Root package patches

| File | Description |
|---|---|
| `v1.2.0/serviceconfig_compat.go` | ServiceConfig sealed interface (early, no `serviceconfig.Config`) |
| `v1.2.0/methodconfig_alias.go` | `MethodConfig` alias to `internal/methodconfig` |
| `v1.2.0/internal/methodconfig/methodconfig.go` | Shared MethodConfig type (early fields, no RetryPolicy) |
| `v1.5.2/connectivity_compat.go` | `ConnectivityState` type + consts re-exported from `connectivity` |
| `v1.6.0/grpclb_compat.go` | `AddressType`, `AddrMetadataGRPCLB` retained |
| `v1.8.0/serviceconfig_compat.go` | ServiceConfig sealed interface (with `LBPolicy() *string`) |
| `v1.9.0/balancer_removed_compat.go` | `NewGRPCLBBalancer`, `WithBalancerBuilder` retained |
| `v1.10.0/resolver_removed_compat.go` | `WithResolverUserOptions` retained |
| `v1.12.0/channelz_adapter.go` | ChannelzMetric private adapter (channelz pkg) |
| `v1.13.0/channelz_adapter.go` | ChannelzMetric private adapter (internal/channelz pkg) |
| `v1.13.0/grpclb_removed_compat.go` | `NewLBBuilderWithFallbackTimeout` retained |
| `v1.14.0/balancer_removed_compat.go` | `NewGRPCLBBalancer`, `WithBalancerBuilder` retained |
| `v1.14.0/methodconfig_alias.go` | `MethodConfig` + `RetryPolicy` alias |
| `v1.14.0/internal/methodconfig/methodconfig.go` | Shared MethodConfig type (with RetryPolicy) |
| `v1.15.0/channelz_adapter.go` | Empty — grpc-go provides adapters natively |
| `v1.22.0/serviceconfig_compat.go` | ServiceConfig sealed interface (embeds `serviceconfig.Config`) |
| `v1.23.0/waitforhandshake_compat.go` | `WithWaitForHandshake` retained |
| `v1.25.0/serviceconfig_compat.go` | ServiceConfig sealed interface variant |
| `v1.30.0/grpclb_compat.go` | Full v1 balancer API: `Balancer`, `Address`, `RoundRobin`, `WithBalancer`, etc. |
| `v1.30.0/balancer_removed_compat.go` | `WithBalancerBuilder` retained |
| `v1.30.0/resolver_removed_compat.go` | `WithResolverUserOptions` retained |
| `v1.30.0/naming/naming.go` | Full `naming` package retained |
| `v1.30.0/internal/balancerseal/seal.go` | SubConn/ClientConn seal interfaces |
| `v1.46.0/dialoptions_removed_compat.go` | `WithBalancerName`, `WithChannelzParentID` retained |
| `v1.60.0/dialoptions_removed_compat.go` | `WithServiceConfig`, `WithBalancerName`, `WithChannelzParentID` retained |
| `v1.60.0/resolver_newserviceconfig_compat.go` | `ccResolverWrapper.NewServiceConfig` stub |
| `v1.63.0/serviceconfig_compat.go` | ServiceConfig sealed interface (LB field removed, `LBPolicy()` returns nil) |
| `v1.66.0/sharedbufferpool_compat.go` | Full SharedBufferPool adapter system |

### Subpackage patches

| File | Description |
|---|---|
| `v1.2.0/stats/stats_compat.go` | Global stats handler functions retained |
| `v1.17.0/credentials/credentials_compat.go` | `TLSInfo.GetChannelzSecurityValue` retained |
| `v1.27.0/balancer/balancer_compat.go` | `PickOptions = PickInfo` alias |
| `v1.27.0/resolver/resolver_compat.go` | `BuildOption`, `ResolveNowOption` aliases |
| `v1.30.0/balancer/balancer_base.go` | `BaseBalancer` with `ExitIdle()` no-op |
| `v1.31.0/balancer/balancer_v2_compat.go` | `V2Balancer`, `V2Picker` aliases |
| `v1.31.0/balancer/base/base_v2_compat.go` | `NewBalancerBuilderV2`, `V2PickerBuilder` aliases |
| `v1.33.1/connectivity/connectivity_compat.go` | `Reporter` interface retained |
| `v1.34.0/credentials/credentials_compat.go` | `Invalid` const, `GetChannelzSecurityValue` |
| `v1.34.0/internal/serviceconfig/mc_alias.go` | MethodConfig/RetryPolicy aliases to shared pkg |
| `v1.58.0/resolver/resolver_compat.go` | `BuildOption`, `ResolveNowOption`, `AddressType`, `UnregisterForTesting` |
| `v1.6.0/metadata/metadata_compat.go` | `NewContext`, `FromContext` aliases |
| `v1.61.0/metadata/metadata_compat.go` | `NewContext`, `FromContext`, `FromOutgoingContextRaw` |
| `v1.64.1/metadata/metadata_compat.go` | Above + `MD.String()` method |
| `v1.69.0/stats/stats_compat.go` | Global stats + census integration stubs |

---

## Version-by-Version Patch Map

Which patches are active at each version range. Patches accumulate —
a patch introduced at v1.X.0 remains active for all subsequent versions
unless superseded by a later version-specific patch.

| Version | New Patches Applied |
|---|---|
| v1.2.0 | `serviceconfig_compat.go`, `methodconfig_alias.go`, `internal/methodconfig/methodconfig.go`, `stats/stats_compat.go` |
| v1.5.2 | `connectivity_compat.go` |
| v1.6.0 | `grpclb_compat.go`, `metadata/metadata_compat.go` |
| v1.8.0 | `serviceconfig_compat.go` (supersedes v1.2.0 version) |
| v1.9.0 | `balancer_removed_compat.go` |
| v1.10.0 | `resolver_removed_compat.go` |
| v1.12.0 | `channelz_adapter.go` |
| v1.13.0 | `channelz_adapter.go` (supersedes), `grpclb_removed_compat.go` |
| v1.14.0 | `balancer_removed_compat.go` (supersedes), `resolver_removed_compat.go` (supersedes), `methodconfig_alias.go` (supersedes), `internal/methodconfig/methodconfig.go` (supersedes) |
| v1.15.0 | `channelz_adapter.go` (empty, supersedes) |
| v1.17.0 | `credentials/credentials_compat.go` |
| v1.22.0 | `serviceconfig_compat.go` (supersedes) |
| v1.23.0 | `waitforhandshake_compat.go` |
| v1.25.0 | `serviceconfig_compat.go` (supersedes) |
| v1.27.0 | `balancer/balancer_compat.go`, `resolver/resolver_compat.go` |
| v1.30.0 | `grpclb_compat.go` (supersedes), `balancer_removed_compat.go` (supersedes), `resolver_removed_compat.go` (supersedes), `naming/naming.go`, `internal/balancerseal/seal.go`, `balancer/balancer_base.go` |
| v1.31.0 | `balancer/balancer_v2_compat.go`, `balancer/base/base_v2_compat.go` |
| v1.33.1 | `connectivity/connectivity_compat.go` |
| v1.34.0 | `credentials/credentials_compat.go` (supersedes), `internal/serviceconfig/mc_alias.go` |
| v1.46.0 | `dialoptions_removed_compat.go` |
| v1.58.0 | `resolver/resolver_compat.go` (supersedes) |
| v1.60.0 | `dialoptions_removed_compat.go` (supersedes), `resolver_newserviceconfig_compat.go` |
| v1.61.0 | `metadata/metadata_compat.go` (supersedes) |
| v1.63.0 | `serviceconfig_compat.go` (supersedes) |
| v1.64.1 | `metadata/metadata_compat.go` (supersedes) |
| v1.66.0 | `sharedbufferpool_compat.go` |
| v1.69.0 | `stats/stats_compat.go` (supersedes) |

---

## Stability Fix Summary (stability-fixes.yaml)

All 49 steps in the instruction file, organized by fix ID:

| Fix | Action | Description |
|---|---|---|
| A | `seal-interface` | Seal `Stream` with `privateStream()` |
| C | `retain-const` | Retain `SupportPackageIsVersion3` |
| D | `const-to-func` | `Version` const → func |
| E | `struct-to-sealed-interface` | `ServiceConfig` struct → interface |
| E (post) | `text-fixups` | ServiceConfig field access rewrites (20+ patterns) |
| E (private) | `private-field-assertions` | Type assertions for private field access |
| F | `functype-to-interface` | `DialOption` func → interface |
| G | `functype-to-interface` | `ServerOption` func → interface |
| H | `text-fixups` | `MethodConfig` value→pointer fields |
| H2 | `add-field` | `BalancerConfig.Dialer` field |
| L | `const-to-var` | `PickFirstBalancerName` const → var |
| M | `rewrite-value-to-call` | `grpc.Version` → `grpc.Version()` in subpackages |
| N | `const-to-var-in-file` | `pickFirstName` const → var in grpclb |
| O | `remove-method` × 2 | `ChannelzMetric` from ClientConn and Server |
| O (adapter) | `text-fixups` | channelz registration adapter wiring |
| P | `remove-func` | `RegisterChannelz` removal |
| Q | `remove-func` | `WithChannelzParentID` removal (patch provides stable sig) |
| R | `remove-type` × 4 | MethodConfig from root + internal/serviceconfig |
| R (rewrite) | `text-fixups` | retryPolicy→RetryPolicy field names, import cleanup |
| S | `text-fixups` | Remove `WithChannelzParentID` call from grpclb |
| V | `text-fixups` × 4 | Comparability guards on balancer/stats/resolver/health structs |
| W | `relocate-type` × 2 | `status.Status` to `internal/statusimpl` |
| W (rewrite) | `text-fixups` | Rewrite status aliases to statusimpl |
| X | `text-fixups` × 3 | stats field retention (WireLength, Data) |
| Y | `text-fixups` × 3 | resolver field retention (UserOptions, Scheme/Authority, Type) |
| Z | `text-fixups` | PickResult.Metatada typo field retention |
| — | `text-fixups` | SubConn/ClientConn sealing via balancerseal |
| — | `text-fixups` | gracefulswitch/xds/cds seal wiring |
| — | `text-fixups` | Balancer.ExitIdle + BaseBalancer embedding |
| — | `text-fixups` | resolver.ClientConn.NewServiceConfig retention |
| — | `text-fixups` | BuildOptions.ChannelzParentID/MetricsRecorder retention |

---

## Migration Implications

Every deprecated wrapper in this catalog is a candidate for `//go:fix inline`
annotation. When users migrate from grpc-go to stablerpc-go:

1. **Import rewriting**: `google.golang.org/grpc` → `go.stablerpc.io/grpc`
2. **`go fix ./...`**: Inlines deprecated wrappers, modernizing call sites

Examples of inlineable wrappers:
- `WithBalancerName("rr")` → `WithDefaultServiceConfig(JSON)`
- `metadata.NewContext(ctx, md)` → `metadata.NewOutgoingContext(ctx, md)`
- `metadata.FromContext(ctx)` → `metadata.FromIncomingContext(ctx)`
- `credentials.Invalid` → `credentials.InvalidSecurityLevel`
- `V2Balancer` → `Balancer` (type alias, transparent)
- `PickOptions` → `PickInfo` (type alias, transparent)

Non-inlineable wrappers (structural, remain as-is):
- `ServiceConfig` interface (different API shape than original struct)
- `SharedBufferPool` (full adapter, not a simple forwarding function)
- `Balancer` v1 interface (fundamentally different from v2 Builder system)
