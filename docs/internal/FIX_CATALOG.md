# Fix Catalog

Detailed documentation of every breaking change in grpc-go's v1.x history
and the stablerpc-go technique that fixes it. Each entry includes the full
version history, the exact API evolution, and the rationale for the fix.

This is the companion to PLAYBOOK.md §11 (Breaking Change Registry), with
implementation-level depth rather than overview-level summaries.

---

## Fix T: balancer.Balancer Interface Evolution

### Classification
- **Package**: `go.stablerpc.io/grpc/balancer`
- **Type**: Interface method additions/removals on user-implemented interface
- **Severity**: High (breaks all custom load balancer implementations)
- **Technique**: Hindsight interface design + embedded no-op base (PLAYBOOK §2b, §7.5)
- **Transitions affected**: 7 (v1.22.0, v1.24.0, v1.25.0, v1.30.0, v1.31.0, v1.73.0, plus Picker changes)

### Version History

```
v1.8.0  — Balancer interface introduced:
            HandleSubConnStateChange(sc SubConn, state connectivity.State)
            HandleResolvedAddrs(addrs []resolver.Address, err error)
            Close()

v1.22.0 — V2Balancer companion interface added:
            UpdateClientConnState(ClientConnState)
            ResolverError(error)
            UpdateResolverState(resolver.State) error  ← removed at v1.22.0

v1.24.0 — V2Balancer.UpdateClientConnState return type changes:
            UpdateClientConnState(ClientConnState) → UpdateClientConnState(ClientConnState) error
          V2Balancer.ResolverError: added

v1.25.0 — V2Balancer.UpdateClientConnState: changed return type again
            UpdateClientConnState(ClientConnState) error

v1.30.0 — V2Balancer methods merged into Balancer:
            HandleSubConnStateChange: REMOVED
            HandleResolvedAddrs: REMOVED
            UpdateClientConnState: ADDED to Balancer
            UpdateSubConnState: ADDED to Balancer
            ResolverError: ADDED to Balancer

v1.31.0 — V2Balancer: REMOVED (merged into Balancer)
          V2Picker: REMOVED (merged into Picker)

v1.73.0 — Balancer.ExitIdle: ADDED
```

### Why This Is Hard

Go interfaces are structural types. Adding a method to an interface breaks
every external type that implements it — the type no longer satisfies the
interface. Unlike classes in Java/C#, there's no "default method" mechanism.

The `Balancer` interface is user-facing — custom load balancers implement it.
Sealing it (adding an unexported method) is not an option because it would
break all external implementations immediately.

The V2Balancer companion interface (v1.22.0–v1.31.0) was upstream's attempt
to evolve the interface without breaking it, but they eventually gave up and
merged V2 into V1 at v1.30.0 (breaking everyone anyway).

### Fix Strategy (Hindsight)

With complete knowledge of the final interface shape, we define the
`Balancer` interface from v1.8.0 with ALL methods it will ever have:

```go
// balancer/balancer.go at v1.8.0 (with hindsight)
type Balancer interface {
    UpdateClientConnState(ClientConnState) error
    ResolverError(error)
    UpdateSubConnState(SubConn, SubConnState)
    Close()
    ExitIdle()
}
```

Plus an embedded no-op base that provides defaults:

```go
// BaseBalancer provides default no-op implementations of all Balancer
// methods. Embed this in custom balancer implementations for forward
// compatibility — new methods get safe defaults automatically.
type BaseBalancer struct{}

func (BaseBalancer) UpdateClientConnState(ClientConnState) error { return nil }
func (BaseBalancer) ResolverError(error)                         {}
func (BaseBalancer) UpdateSubConnState(SubConn, SubConnState)    {}
func (BaseBalancer) Close()                                      {}
func (BaseBalancer) ExitIdle()                                   {}
```

The removed methods (`HandleSubConnStateChange`, `HandleResolvedAddrs`)
never appear in the interface. Their functionality is superseded by
`UpdateSubConnState` and `UpdateClientConnState` from day one.

The V2Balancer/V2Picker types never exist — the interface has its final
shape from introduction.

### Implementation

1. **Patch `patches/v1.8.0/balancer/balancer_hindsight.go`**: Define
   `BaseBalancer` with all method defaults.

2. **Stability fix `remove-type V2Balancer`**: Remove V2Balancer and V2Picker
   type declarations when they appear (v1.22.0–v1.30.0).

3. **Stability fix `text-fixups`**: Rewrite internal code that calls
   `HandleSubConnStateChange` to call `UpdateSubConnState`. Rewrite
   code that calls `HandleResolvedAddrs` to call `UpdateClientConnState`.

4. **Stability fix `remove-method`**: Remove `HandleSubConnStateChange`
   and `HandleResolvedAddrs` from the Balancer interface at v1.8.0
   (they're replaced by the hindsight methods).

5. **All internal Balancer implementations** must embed `BaseBalancer`
   or implement the full interface. The AST toolkit handles this via
   `text-fixups` adding `BaseBalancer` embedding to each implementor.

### Affected Internal Implementations

At v1.8.0:
- `balancer/base/baseBalancer` (balancer/base/balancer.go)
- `pickfirst` (pickfirst.go)
- `grpclbBalancer` (grpclb.go → balancer/grpclb/grpclb.go at v1.13.0)

At v1.46.0+ (additional implementations appear):
- `internal/balancer/gracefulswitch.balancerWrapper`
- `internal/balancer/stub.bal`
- `internal/balancergroup` types
- `xds/internal/balancer/*` types

Each must either embed `BaseBalancer` or implement the full interface.

### Verification

After this fix, gorelease should report zero incompatible changes for
`go.stablerpc.io/grpc/balancer` at every transition where method
additions were previously reported:
- v1.8.2→v1.9.0: `ClientConn.ResolveNow: added` → now present from v1.8.0
- v1.36.1→v1.37.0: `ClientConn.UpdateAddresses: added` → sealed or present
- v1.45.0→v1.46.0: `BuildOptions.ChannelzParentID` type change → separate fix
- v1.50.1→v1.51.0: `SubConn.GetOrBuildProducer: added` → sealed SubConn
- v1.57.2→v1.58.0: `SubConn.Shutdown: added` → sealed SubConn
- v1.68.2→v1.69.0: `SubConn.RegisterHealthListener: added` → sealed SubConn
- v1.70.0→v1.71.0: `ClientConn.MetricsRecorder: added` → sealed ClientConn
- v1.73.1→v1.74.0: `Balancer.ExitIdle: added` → present from v1.8.0

### go:fix inline Annotation

```go
// Deprecated: use UpdateSubConnState instead.
//go:fix inline
func HandleSubConnStateChange(sc SubConn, state connectivity.State) {
    UpdateSubConnState(sc, SubConnState{ConnectivityState: state})
}
```

---

## Fix T.2: balancer.Picker Interface Evolution

### Classification
- **Package**: `go.stablerpc.io/grpc/balancer`
- **Type**: Interface signature change
- **Transitions affected**: 1 (v1.29.1→v1.30.0)

### Version History

```
v1.8.0  — Picker.Pick(ctx context.Context, info PickInfo) (SubConn, func(DoneInfo), error)
v1.30.0 — Picker.Pick(info PickInfo) (PickResult, error)
           (context removed, SubConn+done wrapped in PickResult)
```

### Fix Strategy

With hindsight, define `Picker.Pick` with the final signature from v1.8.0.
The `context.Context` parameter was never used by the balancer infrastructure
(it was always `context.TODO()`). The `PickResult` struct wrapping is a
mechanical change.

---

(More entries to follow for each fix: status.Status type identity,
resolver.ClientConn.UpdateState return type, credentials.OtherChannelzSecurityValue,
health/grpc_health_v1 proto evolution, stats field removals, mem.Reader
interface→struct, grpclog.LoggerV2 methods, etc.)
