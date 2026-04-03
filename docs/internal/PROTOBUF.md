# The Protobuf Problem

*Planning document for stablerpc-go's protobuf migration strategy.*

---

## 1. Summary

The Go protobuf ecosystem underwent a major migration in March 2020:
from `github.com/golang/protobuf` (APIv1) to
`google.golang.org/protobuf` (APIv2). This migration was executed
with extraordinary care by the Go protobuf team — a years-long
effort that touched every Go program using protocol buffers. Every
Go programmer in the world needed to understand the change.

stablerpc-go's stabilization replay must cross this transition.
The 5 OTel validation repositories must work on both sides of it.
This document plans how.

**The good news:** protobuf does NOT force stablerpc-go to v2. The
stable core's public API does not expose `proto.Message` — the
transition is absorbed internally. But the complexity is real and
the details matter.

## 2. The Two Protobuf Modules

| Module | Role | Current Version | Status |
|--------|------|-----------------|--------|
| `github.com/golang/protobuf` | APIv1 (legacy wrapper) | v1.5.4 | Deprecated; maintained indefinitely as thin wrapper over APIv2 |
| `google.golang.org/protobuf` | APIv2 (new implementation) | v1.36.11 | Active, canonical |

### 2.1 Why Two Modules Exist

The original `github.com/golang/protobuf` (2010) defined
`proto.Message` as a marker interface:

```go
// APIv1 Message (github.com/golang/protobuf/proto)
type Message interface {
    Reset()
    String() string
    ProtoMessage()
}
```

This interface describes nothing about what a message *is* — it
is a marker. Programs that needed to introspect message fields had
to use Go reflection and assume a struct layout that happened to
match what `protoc-gen-go` generated. Custom implementations,
map-backed messages, and dynamic types would crash or behave
unpredictably.

The new `google.golang.org/protobuf` (2020) defines `proto.Message`
as a behavioral interface:

```go
// APIv2 Message (google.golang.org/protobuf/proto)
type Message interface {
    ProtoReflect() protoreflect.Message
}
```

This single method returns a reflective view of the message,
enabling programmatic introspection without Go reflection hacks.
The interface change is incompatible — a new module path was
required.

### 2.2 The Bridge Mechanism

The migration was designed so both modules can coexist in a single
binary with a single runtime:

- `github.com/golang/protobuf@v1.3.x` is the last "pure" APIv1
  release (no APIv2 dependency).
- `github.com/golang/protobuf@v1.4.0` is APIv1 **reimplemented in
  terms of APIv2**. Same API, new underlying implementation. This
  is the bridge version. It added `proto.MessageV1()` and
  `proto.MessageV2()` conversion functions.
- `google.golang.org/protobuf@v1.20.0` is APIv2. It depends on
  `github.com/golang/protobuf@v1.4.0`, ensuring any program using
  APIv2 automatically gets the bridged APIv1.

Version numbering was chosen to avoid ambiguity: APIv1 will never
reach v1.20, so version number alone distinguishes them.

The bridge guarantees: **in any Go binary, there is exactly one
protobuf runtime**, regardless of whether code imports the old or
new module path. Programs can mix APIv1 and APIv2 imports freely.

### 2.3 The `protoadapt` Package

`google.golang.org/protobuf/protoadapt` provides explicit
conversion:

```go
type MessageV1 = protoiface.MessageV1  // the old interface
type MessageV2 = proto.Message          // the new interface

func MessageV1Of(m MessageV2) MessageV1
func MessageV2Of(m MessageV1) MessageV2
```

grpc-go uses this in exactly one place: the codec layer
(`encoding/proto/proto.go`), where it accepts either message type
during marshal/unmarshal. This bridge is internal — invisible to
users.

### 2.4 The `protoimpl.EnforceVersion` Mechanism

All generated `*.pb.go` files contain:

```go
_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
```

This statically ensures the generator and runtime versions are
within ~1 year of each other. If you regenerate protos with a new
`protoc-gen-go` but link against an old runtime (or vice versa),
the build fails at compile time. The enforced version number (20)
may increment in future protobuf releases.

**Implication for replay:** as we advance through grpc-go versions,
the `EnforceVersion` number in generated `*.pb.go` files may change.
We must track compatible protobuf runtime versions in per-version
artifacts.

## 3. The `protoc-gen-go` / `protoc-gen-go-grpc` Split

Before the migration, `github.com/golang/protobuf/protoc-gen-go`
generated everything: message types AND gRPC service stubs in a
single `*.pb.go` file.

After the migration, code generation split into two plugins:

| Plugin | Source | Generates | Contents |
|--------|--------|-----------|----------|
| `protoc-gen-go` | `google.golang.org/protobuf/cmd/protoc-gen-go` | `*.pb.go` | Message types, enums, extensions |
| `protoc-gen-go-grpc` | `google.golang.org/grpc/cmd/protoc-gen-go-grpc` | `*_grpc.pb.go` | Service client/server stubs |

This split is clean: message definitions are purely protobuf
concerns; service stubs are purely gRPC concerns. The two plugins
run independently via `protoc`.

**Key question for Phase 1:** At which grpc-go version was
`cmd/protoc-gen-go-grpc` introduced? Before that version, the
stabilization process deals with combined `*.pb.go` files. After
it, the split applies.

## 4. Hardcoded Import Paths in `protoc-gen-go-grpc`

The generator (`grpc-go/cmd/protoc-gen-go-grpc/grpc.go`, lines
32–35) hardcodes exactly 4 import path constants:

```go
const (
    contextPackage = protogen.GoImportPath("context")
    grpcPackage    = protogen.GoImportPath("google.golang.org/grpc")
    codesPackage   = protogen.GoImportPath("google.golang.org/grpc/codes")
    statusPackage  = protogen.GoImportPath("google.golang.org/grpc/status")
)
```

Every generated `*_grpc.pb.go` file imports these 3 gRPC packages
(plus `context`). These are the ONLY gRPC-specific paths in the
generator.

The generator itself depends on `google.golang.org/protobuf/compiler/protogen`
for the code generation framework. This is protobuf infrastructure
and is NOT forked by stablerpc-go.

The `go.mod` for `protoc-gen-go-grpc`:

```
module google.golang.org/grpc/cmd/protoc-gen-go-grpc

require (
    google.golang.org/grpc v1.70.0
    google.golang.org/protobuf v1.36.10
)
```

## 5. `protoc-gen-go-stablerpc`: No Fork Needed

Since `cmd/protoc-gen-go-grpc` lives inside the grpc-go repository,
the global import path rewriting in `stablerpc-advance` already
handles everything automatically:

**Already handled by `google.golang.org/grpc` → `stablerpc.io/grpc`
rewriting:**

- The 3 `GoImportPath` constants in `grpc.go` (lines 32–35)
- The `go.mod` module path
- The `SupportPackageIsVersion9` reference (line 183)
- The `google.golang.org/grpc` dependency in `go.mod`

**Additional rules needed in `stablerpc-advance` (2 only):**

1. **Rename directory:** `cmd/protoc-gen-go-grpc/` →
   `cmd/protoc-gen-go-stablerpc/`

2. **Rename string literals in `main.go`:** 3 occurrences of the
   string `"protoc-gen-go-grpc"`:
   - Doc comment line 19: `// protoc-gen-go-grpc is a plugin...`
   - Doc comment line 23: `//   protoc-gen-go-grpc`
   - Printf line 54: `fmt.Printf("protoc-gen-go-grpc %v\n", version)`

**NOT changed:**

- Output file suffix stays `_grpc.pb.go` — the wire protocol is
  still gRPC; only the import paths inside change.
- The code generation framework dependency
  (`google.golang.org/protobuf/compiler/protogen`) is unchanged —
  it is protobuf infrastructure, not gRPC-specific.

This means `protoc-gen-go-stablerpc` appears in the version history
at whatever grpc-go release first introduced `cmd/protoc-gen-go-grpc`.
Before that release, the combined `protoc-gen-go` handles everything
and stablerpc-go has no separate plugin to manage.

## 6. The `genproto` Dependency

grpc-go depends on `google.golang.org/genproto/googleapis/rpc` for
canonical protobuf-generated types:

| Package | Usage in grpc-go |
|---------|-----------------|
| `googleapis/rpc/status` | The `status` package wraps `*spb.Status` internally |
| `googleapis/rpc/code` | Test-only: canonical code enum values |
| `googleapis/rpc/errdetails` | Examples: error detail types |

**stablerpc-go does NOT fork genproto.** The `status` package wraps
genproto types internally — the wrapper is the public API surface,
not the genproto type itself. genproto is an inherited transitive
dependency, used at the implementation layer.

genproto is auto-generated from `.proto` files and publishes
date-stamped pseudo-versions. It changes frequently but rarely
breaks. It should be a monitored dependency in per-version
artifacts but is not a stability concern for the v1.x contract.

## 7. Why Protobuf Does NOT Force stablerpc-go v2

The stable core (Tier 1 packages) does not expose `proto.Message`
in its public API surface. Users interact with:

- `grpc.Dial()` / `grpc.NewClient()` → returns `*grpc.ClientConn`
- `grpc.NewServer()` → returns `*grpc.Server`
- `RegisterXxxServer(s, impl)` → generated function, user's type
- `NewXxxClient(cc)` → generated function, returns stub
- `codes.Code`, `status.Status` → pure Go types
- `metadata.MD` → `map[string][]string`
- `credentials.TransportCredentials` → interface (open, see §3.3
  of STABLERPC.md)

**The codec interface uses `interface{}` / `any`, not
`proto.Message`:**

```go
// grpc.Codec (early versions)
type Codec interface {
    Marshal(v interface{}) ([]byte, error)
    Unmarshal(data []byte, v interface{}) error
    String() string
}

// encoding.CodecV2 (current)
type CodecV2 interface {
    Marshal(v any) (mem.BufferSlice, error)
    Unmarshal(data mem.BufferSlice, v any) error
    Name() string
}
```

The `protoadapt` bridge is used inside the codec implementation to
accept both APIv1 and APIv2 messages. This is invisible to users —
they never see `proto.Message` in the gRPC API.

**The one exception to monitor:** if `google.golang.org/protobuf`
itself ever ships a v2 (breaking the protobuf Go runtime), that
might cascade. This is unprecedented and unlikely — the protobuf
team explicitly designed APIv2's module path to avoid needing a v2.
But it is acknowledged as a possible future forcing function per §4
decision 5 of STABLERPC.md.

## 8. OTel Validation: Protobuf Dimensions

### 8.1 OTLP Proto Bindings

The 5th validation repository, `opentelemetry-proto-go`
(`go.opentelemetry.io/proto/otlp`), provides generated OTLP
protobuf bindings. These bindings contain:

- `*.pb.go` files (message types) — generated by `protoc-gen-go`
- `*_grpc.pb.go` files (service stubs) — generated by
  `protoc-gen-go-grpc`

The service stubs import `google.golang.org/grpc`. For stablerpc-go
validation, there are two approaches:

**Approach A: `replace` directive only.** Add
`replace google.golang.org/grpc => stablerpc.io/grpc` to `go.mod`.
This works if the generated stubs reference grpc-go types only by
import path (not by embedded constants that encode the module path
as string values).

**Approach B: Regenerate stubs.** Run `protoc-gen-go-stablerpc`
on the OTLP `.proto` files to produce stubs importing
`stablerpc.io/grpc`. The `*.pb.go` message files are unchanged.

**Phase 3 must determine which approach works.** Approach A is
simpler; Approach B is more correct. The `SupportPackageIsVersion`
constant in generated stubs may force Approach B since it references
a symbol in the grpc package by import path.

### 8.2 Protobuf Versions Across OTel Repos

Current state (HEAD of each repo):

| Repo | `google.golang.org/protobuf` | `github.com/golang/protobuf` | OTLP Proto Module |
|------|------------------------------|------------------------------|-------------------|
| opentelemetry-go | None in root | None | `go.opentelemetry.io/proto/otlp v1.10.0` (in exporters) |
| opentelemetry-go-contrib | v1.36.11 | — | `go.opentelemetry.io/proto/otlp v1.10.0` |
| opentelemetry-collector | v1.36.11 (in pdata) | — | `go.opentelemetry.io/proto/slim/otlp v1.10.0` |
| opentelemetry-collector-contrib | v1.36.11 | — | Via collector pdata |
| opentelemetry-proto-go | v1.36.11 | — | IS the OTLP proto module |

**Note:** The Collector uses a **slim** OTLP variant
(`go.opentelemetry.io/proto/slim/otlp`) that strips unnecessary
proto features for smaller binary size. Both slim and full variants
contain `*_grpc.pb.go` service stubs.

### 8.3 gogo-protobuf

`github.com/gogo/protobuf` (v1.3.2) appears in:

- `opentelemetry-go-contrib`: Jaeger remote sampler
- `opentelemetry-collector-contrib`: testbed, Jaeger translators

gogo-protobuf is deprecated and being migrated away. Per §6 of
STABLERPC.md, gogo-related breakage is OTel-internal and out of
scope. Our validation suite should not fail due to gogo changes —
if it does, we document the failure as OTel-internal breakage.

### 8.4 Catalog of gRPC Service Stubs in OTel

The following `*_grpc.pb.go` files across the OTel repos import
`google.golang.org/grpc` and would need either `replace` directives
or regeneration:

| Repo | Location | Service |
|------|----------|---------|
| opentelemetry-collector | `pdata/internal/otelgrpc/` | ProfilesService, TracesService, MetricsService, LogsService |
| opentelemetry-collector-contrib | `receiver/yanggrpcreceiver/internal/proto/` | gRPCMdtDialout |
| opentelemetry-go-contrib | `instrumentation/.../otelgrpc/example/api/` | HelloService (example) |
| opentelemetry-proto-go | `otlp/collector/*/v1/` | OTLP collector services |

**A complete catalog must be built during Phase 3** by searching
all repos for `*_grpc.pb.go` files.

## 9. Historical Replay: The Proto Transition

### 9.1 Timeline

| grpc-go Era | Protobuf State | Replay Impact |
|-------------|---------------|--------------|
| v1.0.0 – v1.14.x | No `go.mod`; `github.com/golang/protobuf` only | Synthesize `go.mod`; old `protoc-gen-go` generates combined message+service files |
| v1.15.x – v1.30.x | `go.mod` added; still primarily APIv1 | Track when APIv2 first appears in `go.mod` |
| ~v1.30.x – v1.35.x | Transition: APIv2 dependency appears; `protoc-gen-go-grpc` introduced | The split happens; service stubs move to separate files |
| v1.36.x – HEAD | Fully APIv2; `protoadapt` bridge in codec | Current state; stable |

### 9.2 Key Questions for Phase 1

1. **Which grpc-go release first adds `google.golang.org/protobuf`
   to `go.mod`?** This is when the protobuf transition enters the
   replay. Before this, all protobuf interaction is APIv1.

2. **Which grpc-go release first introduces
   `cmd/protoc-gen-go-grpc`?** This is when `protoc-gen-go-stablerpc`
   first appears in the version history.

3. **Which grpc-go release first adds `protoadapt` usage?** This
   marks when the codec layer starts accepting both APIv1 and APIv2
   messages.

4. **How did the generated stub format change?** Before the split,
   `protoc-gen-go` generated service stubs with different boilerplate
   than `protoc-gen-go-grpc`. The transition point may require a
   one-time regeneration step in the replay.

5. **Which gomod-synth versions in our workspace span the
   transition?** Map the transition against the existing
   `gomod-synth/v1.X.Y/` directories.

### 9.3 Pre-Split Era Strategy

Before `protoc-gen-go-grpc` exists, generated gRPC service stubs
live inside `*.pb.go` files produced by
`github.com/golang/protobuf/protoc-gen-go`. The gRPC plugin was
an internal component of that generator.

In this era, stablerpc-go's import rewriting process handles the
generated files the same as any other `.go` file — the
`google.golang.org/grpc` import paths in the generated code are
rewritten mechanically. No separate protoc plugin is needed because
the stubs are not generated separately.

### 9.4 Post-Split Era Strategy

After the split, `cmd/protoc-gen-go-grpc` exists in the grpc-go
tree. The stabilization process:

1. Rewrites its import path constants mechanically (free)
2. Renames the directory and string literals (2 rules)
3. The generated `*_grpc.pb.go` files checked into the grpc-go tree
   are rewritten mechanically like all other Go files

No regeneration is needed during the replay — the import rewriting
is textual. Regeneration is only needed if someone uses
`protoc-gen-go-stablerpc` to generate NEW stubs from `.proto` files.

## 10. The `google.golang.org/protobuf` Dependency: What We Do NOT Fork

stablerpc-go does NOT fork any part of `google.golang.org/protobuf`:

- **Not the runtime** (`proto`, `protoreflect`, `protoimpl`, etc.)
- **Not the code generator** (`cmd/protoc-gen-go`)
- **Not the compiler library** (`compiler/protogen`)
- **Not the reflection packages** (`reflect/protodesc`, etc.)
- **Not the well-known types** (`types/known/*`)

Message types are identical whether using grpc-go or stablerpc-go.
The protobuf ecosystem is orthogonal to the gRPC stability problem.

The sole interaction point is the codec layer, which uses
`google.golang.org/protobuf/proto` for marshaling and
`google.golang.org/protobuf/protoadapt` for APIv1 compatibility.
Both are consumed as dependencies, not forked.

## 11. Risk Assessment

### 11.1 Low Risk: The v2 Question

The protobuf migration does not force stablerpc-go v2 because:

1. The stable core does not expose `proto.Message` in its API
2. The codec uses `interface{}` / `any`, hiding the message type
3. `protoadapt` absorbs the v1/v2 bridge internally
4. `genproto` types are wrapped, not exposed

### 11.2 Medium Risk: `EnforceVersion` Drift

If the enforced version number (currently 20) changes in a future
`google.golang.org/protobuf` release, all generated `*.pb.go` files
must be regenerated. This affects grpc-go's internal generated files
and all OTel repos. During replay this is mechanical; going forward
it requires coordination.

### 11.3 Medium Risk: OTel Proto-Go Stubs

The `opentelemetry-proto-go` repository contains generated
`*_grpc.pb.go` files importing `google.golang.org/grpc`. Whether
`replace` directives suffice or regeneration is required depends on
how the `SupportPackageIsVersion` constant is resolved. This must
be tested empirically in Phase 3.

### 11.4 Low Risk: gogo-protobuf

Present only in Jaeger-related OTel components. Being deprecated.
OTel-internal, out of scope per STABLERPC.md §6.

### 11.5 Negligible Risk: `genproto`

Auto-generated, date-stamped, wrapped internally by grpc-go's
`status` package. Not exposed in stable API surface.

## 12. Phases

### Phase 1: Historical Proto Timeline (Research)

1. Identify the exact grpc-go tag where `google.golang.org/protobuf`
   first appears in `go.mod`
2. Identify when `cmd/protoc-gen-go-grpc` was first created
3. Map these against the `gomod-synth/v1.X.Y/` versions
4. Document how generated stub format changed across the transition
5. Verify that the pre-split era generated files are handled by
   textual import rewriting

### Phase 2: `protoc-gen-go-stablerpc` (No Fork Needed)

Handled automatically by the existing import rewriting process:

- The 3 `GoImportPath` constants → rewritten by global rule
- The `go.mod` module path → rewritten by global rule
- The `SupportPackageIsVersion` reference → rewritten by global rule

Only 2 additional rules in `stablerpc-advance`:

1. Rename directory: `cmd/protoc-gen-go-grpc/` →
   `cmd/protoc-gen-go-stablerpc/`
2. Rename 3 string literals of `"protoc-gen-go-grpc"` in `main.go`

### Phase 3: OTel Proto Stub Audit

1. Catalog every `*_grpc.pb.go` file across the 5 OTel repos
2. Test whether `replace google.golang.org/grpc => stablerpc.io/grpc`
   alone suffices (Approach A)
3. If not, build a regeneration pipeline using
   `protoc-gen-go-stablerpc` (Approach B)
4. Determine if `go.opentelemetry.io/proto/otlp` (and slim variant)
   needs modification or just `replace` directives

### Phase 4: Playbook Amendment

1. Add protobuf transition as a documented stabilization event
2. Document the `proto.Message` interface transition strategy
3. Document the `protoc-gen-go` / `protoc-gen-go-grpc` split point
4. Add `genproto` and `protoimpl.EnforceVersion` tracking to
   per-version artifacts
5. Add `protoc-gen-go-stablerpc` to the release verification
   pipeline (§8 of STABLERPC.md)

## 13. Open Questions (Resolved)

1. **At which grpc-go version does the protoc-gen-go-grpc split
   occur?** `cmd/protoc-gen-go-grpc` first appears at **v1.30.0**.
   ✅ Resolved: Phase 1 research, iteration 6.

2. **Does `replace` suffice for OTel proto-go stubs, or must we
   regenerate?** Neither `replace` nor `vendor` works for
   `gorelease` verification (it strips both). Instead we use a
   **type-alias bridge served via file GOPROXY** — see
   AGENT_DESIGN.md §"The GOPROXY Bridge". For OTel downstream
   validation, `replace` directives will work since we control
   the build environment directly.
   ✅ Resolved: iteration 6.

3. **How does the slim OTLP variant differ from full?** OTel uses
   **only the full variant** (`go.opentelemetry.io/proto/otlp`),
   never `go.opentelemetry.io/proto/slim/otlp`. The full variant's
   `collector/` subpackages contain `*_grpc.pb.go` service stubs
   (`Register*Server`, `*_ServiceDesc`, `New*ServiceClient`) that
   cross the grpc boundary. Non-collector packages (`trace/v1`,
   `metrics/v1`, `logs/v1`, `resource/v1`, `common/v1`) are
   message-only and don't reference grpc types.
   ✅ Resolved: iteration 6.

4. **Are there any grpc-go releases that changed the
   `protoc-gen-go-grpc` output format in a breaking way?** The
   `use_generic_streams_experimental` feature (default true) changes
   streaming method signatures to generic types
   (`grpc.ServerStreamingClient[T]`, etc.), but the core bridge
   boundary types are **completely unaffected**: `CallOption`,
   `ClientConnInterface`, `ServiceRegistrar`, `ServiceDesc` remain
   identical. The generic stream types wrap `ClientStream`/
   `ServerStream` internally, so our stream aliases also remain
   correct. Other historical changes (`*grpc.Server` →
   `grpc.ServiceRegistrar` in register funcs, exported
   `Foo_ServiceDesc` vars) predate our bridge activation at v1.32.0.
   ✅ Resolved: iteration 6.

5. **What is the earliest OTel release that uses APIv2?**
   `opentelemetry-collector` root go.mod adopted
   `google.golang.org/protobuf` on **2020-07-24** (v1.23.0).
   `opentelemetry-go` root go.mod never directly requires it;
   nested modules (OTLP exporters) first pick it up **2021-03-20**
   (v1.25.0). Today APIv2 is deep and broad: 137 files in
   collector, 284 in collector-contrib. For downstream validation,
   the OTLP collector service stubs will have the same type-identity
   problem — solvable via `replace` directives since we control the
   build environment.
   ✅ Resolved: iteration 6.

## 14. The Type-Alias Bridge (Iteration 6)

The 96 subpackage build errors from iteration 5 were caused by **type
identity mismatch**: external proto stubs (envoy, cncf/xds) import
`google.golang.org/grpc` and expect `grpc.CallOption`, etc., but our
module provides `stablerpc.CallOption`. Go's nominal type system treats
these as incompatible.

### Solution

A **type-alias bridge module** that declares `module google.golang.org/grpc`
but whose source is entirely Go type aliases pointing to stablerpc types:

```go
package grpc
import stablerpc "github.com/jmacd/stablerpc-go"
type CallOption = stablerpc.CallOption  // alias = same type at compile time
```

This bridge is served via the local **file-based GOPROXY** at
`/tmp/gorelease-proxy/`, which gorelease honors even though it strips
`replace` directives. See AGENT_DESIGN.md §"The GOPROXY Bridge" for the
complete technical design including proxy layout, version resolution
strategy, cache clearing, and the full boundary type inventory.

## References

- [A new Go API for Protocol Buffers](https://go.dev/blog/protobuf-apiv2)
  — Go blog, March 2020. The canonical explanation of the migration.
- [google.golang.org/protobuf](https://pkg.go.dev/google.golang.org/protobuf)
  — APIv2 module. See the Historical Legacy section.
- [github.com/golang/protobuf](https://github.com/golang/protobuf)
  — APIv1 module. "Superseded by google.golang.org/protobuf."
- [protoadapt](https://pkg.go.dev/google.golang.org/protobuf/protoadapt)
  — Bridge package: `MessageV1Of()` / `MessageV2Of()`.
- [protoc-gen-go](https://pkg.go.dev/google.golang.org/protobuf/cmd/protoc-gen-go)
  — Message-only code generator (post-split).
- [protoc-gen-go-grpc](https://grpc.io/docs/languages/go/quickstart/)
  — Service stub code generator (post-split).
- [protobuf-go releases](https://github.com/protocolbuffers/protobuf-go/releases)
  — 35 releases, latest v1.36.11 (Dec 2025).
- [golang/protobuf releases](https://github.com/golang/protobuf/releases)
  — 22 releases, latest v1.5.4 (Mar 2024).

### Codebase References

| File | What It Contains |
|------|-----------------|
| `grpc-go/cmd/protoc-gen-go-grpc/grpc.go` | Hardcoded import paths (lines 32–35), code generation logic |
| `grpc-go/cmd/protoc-gen-go-grpc/main.go` | Plugin entry point, version `1.6.0`, 2 flags |
| `grpc-go/cmd/protoc-gen-go-grpc/go.mod` | Depends on `google.golang.org/protobuf v1.36.10` |
| `grpc-go/encoding/proto/proto.go` | Sole `protoadapt` usage: `messageV2Of()` bridge function |
| `grpc-go/go.mod` | Root protobuf deps: `google.golang.org/protobuf v1.36.10`, `github.com/golang/protobuf v1.5.4` |
| `grpc-go/scripts/regenerate.sh` | Full proto regeneration workflow, tool installation, import path mappings |

---

*"The architects of Google protobufs in Go have been very careful
about this migration. The migration they did was complex and careful
and still every Go programmer in the world needed to understand
their actions."*
