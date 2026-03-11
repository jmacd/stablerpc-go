# grpc-go v1.x API Compatibility Analysis

Exhaustive `gorelease` analysis of every consecutive semver tag pair in
`google.golang.org/grpc` from v1.15.0 (first tag with `go.mod`) through v1.65.0.

## Summary

| Metric | Count |
|--------|-------|
| Total consecutive version pairs analyzed | 102 |
| Pairs flagged incompatible by gorelease | **102 (100%)** |
| Pairs where the **only** incompatibility is the `Version` constant | 58 (57%) |
| Pairs with **real** API-breaking changes (beyond `Version`) | **44 (43%)** |

Every single release is flagged because grpc-go exports a `Version` string
constant (`const Version = "1.X.Y"`) that changes with every release. gorelease
correctly flags constant value changes as incompatible (a constant's value could
be used in an array type literal, making a value change a compile error). This is
**not a bug in gorelease** — it's technically correct — but it's a false positive
from a practical standpoint. Nobody uses `grpc.Version` in an array size.

Filtering out the `Version` constant noise, **43% of all version bumps still
contain real, substantive API breaks**.

## Is the `Version` constant a gorelease bug?

**No.** The [apidiff README](https://pkg.go.dev/golang.org/x/exp/apidiff)
explicitly explains why constant value changes are flagged:

> A change to the value of a constant can break compatibility if the value is
> used in an array type:
> ```go
> const C = 1       // old
> const C = 2       // new
> var a [C]int = [1]int{} // fails with new
> ```
> Changes to constant values are rare, and determining whether they are
> compatible or not is better left to the user, so the tool reports them.

The `Version` constant is a string, and this particular risk doesn't apply to
string constants (you can't use a string in an array type). So arguably this is
an **overly conservative detection** — it flags all constant value changes
regardless of type. A refinement would be to only flag integer constant value
changes. But as-is, it's working as designed.

## Categories of Real Breaking Changes

Across all 102 pairs, the real (non-Version) incompatible changes break down as:

| Category | Occurrences | Example |
|----------|-------------|---------|
| Exported symbol removed | 605 | `Address.Type: removed` (v1.58.0) |
| Package removed | 79 | `grpc/go_vet: package removed` (v1.16.0) |
| Method added to interface (breaks implementors) | 38 | `SubConn.Shutdown: added` (v1.58.0) |
| Struct lost comparability | 13 | `DoneInfo: old is comparable, new is not` (v1.16.0) |
| Function signature changed | many | `Picker.Pick` signature rewrite (v1.30.0) |
| Protobuf XXX_ methods removed | ~450 | protobuf v2 migration in v1.33.2 |

## Highlighted Examples

### 1. Patch release removes a package (v1.52.0 → v1.52.1)

```
# google.golang.org/grpc/balancer/grpclb/grpclbstate
## incompatible changes
package removed
```

A package was renamed from `grpclbstate` to `state` **in a patch release**.
The new `grpc/balancer/grpclb/state` package was added as a compatible change,
but the removal of the old import path is a hard compile break for consumers.

### 2. Method removed from metadata.MD in a patch (v1.64.0 → v1.64.1)

```
# google.golang.org/grpc/metadata
## incompatible changes
MD.String: removed
```

A method was **removed from a core type** in a patch release.

### 3. Massive protobuf regeneration (v1.33.1 → v1.33.2)

458 real incompatible changes in a **patch** release. The protobuf v1→v2
migration removed all `XXX_DiscardUnknown`, `XXX_Marshal`, `XXX_Merge`,
`XXX_Size`, `XXX_Unmarshal` methods and `XXX_NoUnkeyedLiteral`,
`XXX_sizecache`, `XXX_unrecognized` fields from generated types across ~15
packages. While these are protobuf implementation details that users shouldn't
depend on, they are technically exported API.

### 4. Core API overhaul (v1.29.1 → v1.30.0)

67 real breaking changes in one minor release. Major removals from the root
`grpc` package:
```
Address: removed
Balancer: removed
BalancerConfig: removed
RoundRobin: removed
WithBalancer: removed
```
Plus complete rewrites of `balancer.Picker.Pick` signature, `base.NewBalancerBuilder`,
and more.

### 5. Struct comparability breaks (v1.15.0 → v1.16.0)

```
# google.golang.org/grpc/balancer
## incompatible changes
DoneInfo: old is comparable, new is not
PickOptions: old is comparable, new is not
```

Adding fields with non-comparable types (maps, slices, func fields) to structs
that were previously comparable breaks any code using `==` on those structs. This
happened repeatedly across the v1.x line.

### 6. Interface method additions (v1.57.2 → v1.58.0)

```
# google.golang.org/grpc/balancer
## incompatible changes
SubConn.Shutdown: added
```

Adding a method to an exported interface without an unexported method is an
incompatible change because any external implementation of that interface will
fail to satisfy it. grpc-go does this regularly.

### 7. Function signature changes in interop (v1.61.2 → v1.62.0)

26 functions in `grpc/interop` had `context.Context` prepended to their
parameter lists — a mass signature rewrite.

### 8. Exported types changing underlying protobuf type (v1.33.1 → v1.33.2)

```
OtherChannelzSecurityValue.Value: changed from
  github.com/golang/protobuf/proto.Message to
  google.golang.org/protobuf/runtime/protoiface.MessageV1
```

The protobuf module migration changed the concrete types of exported struct fields.

## Minor Releases Without Real API Breaks

When excluding the `Version` constant, these minor version bumps were API-compatible:

- v1.35.1 → v1.36.0
- v1.38.1 → v1.39.0
- v1.39.1 → v1.40.0
- v1.42.0 → v1.43.0
- v1.43.0 → v1.44.0
- v1.46.2 → v1.47.0
- v1.48.0 → v1.49.0
- v1.49.0 → v1.50.0
- v1.53.0 → v1.54.0

So roughly **9 out of ~50 minor releases** (18%) managed to avoid real API breaks.

## Conclusions

1. **gorelease is not buggy** — it correctly identifies real incompatible changes.
   The `Version` constant flagging is technically correct but practically noisy
   for string constants.

2. **grpc-go routinely ships breaking changes under v1.x.** 43% of all releases
   (including patches!) contain real API breaks beyond the `Version` constant.

3. **The breaks are not limited to obscure packages.** Core types like
   `balancer.SubConn`, `resolver.Address`, `metadata.MD`, and the root `grpc`
   package itself have had removals and signature changes in minor and patch
   releases.

4. **Protobuf regeneration is a major source of churn.** The v1.33.2 patch alone
   had 458 incompatible changes from the proto v1→v2 migration.

5. **grpc-go treats "v1.x" as a rolling development version**, not a semver
   stability guarantee. Their [compatibility policy](https://github.com/grpc/grpc-go#readme)
   acknowledges this pragmatic approach — they prioritize protocol compatibility
   and provide deprecation notices, but don't treat the Go API surface as frozen.
