# grpc-go v1.x Breaking Changes: Exhaustive Scored Report

Every consecutive release pair from v1.15.0 (first `go.mod` tag) through v1.79.1.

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

## Score Distribution

| Score | Count | % | Description |
|-------|-------|---|-------------|
| 0 | 69 | 50% | No real break (Version constant only) |
| 1 | 3 | 2% | Trivial (test/example packages only) |
| 2 | 8 | 6% | Low (obscure/deprecated/proto internals) |
| 3 | 21 | 15% | Moderate (important subpackages) |
| 4 | 12 | 9% | High (core packages, widely-used interfaces) |
| 5 | 2 | 1% | Severe (mass core API deletion) |

**Releases with score ≥ 3 (real, harmful breaks): 35 out of 139 (25%)**
**Releases with score ≥ 4 (high/severe): 14 out of 139 (10%)**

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

### By the Numbers (v1.15.0 → v1.79.1)

- **139 consecutive release pairs** analyzed
- **35 releases** (25%) contained real, harmful API breaks (score ≥ 3)
- **14 releases** (10%) contained high or severe breaks (score ≥ 4)
- **4 patch releases** shipped real breaking changes
- **0 major version bumps** despite hundreds of incompatible API changes
