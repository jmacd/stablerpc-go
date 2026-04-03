# Independent Assessment: stablerpc-go Convergence Process

*Observer review — March 14, 2026*

---

## Executive Summary

This project is an ambitious and technically coherent effort to produce
a stability-guaranteed republication of grpc-go's entire v1.x release
history (173 tags, 172 transitions) under a new module path
(`go.stablerpc.io/grpc`), verified by `gorelease` at every step. The
plan is sound, the architecture is well-layered, and measurable progress
has been made across 8 completed iterations with a 9th currently running.
The project is approximately 70–80% through Phase 1 convergence, with
clear remaining work items and no fundamental design blockers.

**Verdict: The plan is coherent. The approach is working. The remaining
problems are tractable.**

---

## 1. What's Working Well

### 1.1 The Convergence Loop Is Real

The iteration log shows genuine, measurable progress toward a fixed
point. Each iteration has strictly improved on the last in at least one
dimension:

| Iteration | Root Incompat | Build Errors | Key Achievement |
|-----------|:------------:|:------------:|-----------------|
| 2 (real baseline) | 7 | unknown | Honest measurement |
| 4 | 0 | unknown | Root-package clean |
| 5 | 0 | 96 | Subpackage expansion |
| 6 | 4 | 2 | GOPROXY bridge (-94 build errors) |
| 7 | 4 | 1 | Module rename, isolation |
| 8 | 9 | 0 | Validation hardening (honest numbers) |
| 9 (running) | 2* | 0* | Channelz fixes, symbol retention |

*Iteration 9 is mid-replay (135/172 transitions started, ~110 complete).
Current check-results shows 2 root incompatible and 17 sub incompatible
across 41 results so far — a significant improvement from iteration 8's
9 root / 60 sub, though not yet final.*

The counter-intuitive jump from 4→9 root incompatibles at iteration 8
was correctly diagnosed as an *improvement in measurement fidelity*
rather than a regression — silent gorelease failures were masking real
problems. This kind of honest self-correction is a very good sign.

### 1.2 The Three-Layer Architecture

The separation into instruction files (knowledge), AST toolkit
(mechanics), and runner (orchestration) is clean and appropriate:

- **Instructions** (`stability-fixes.yaml`): 367 lines of YAML
  encoding 15 steps with self-gating conditions. Each step activates
  only when its preconditions are met in the source, allowing a single
  instruction file to work across all 172 transitions. This is elegant.

- **AST Toolkit** (3,733 LOC Go): Real Go AST transforms — not regex.
  The deliberate choice to use `go/ast` + `go/parser` over sed/regex
  for all code transformations is a quality decision that pays for
  itself in correctness. The print→reparse→format pipeline for
  handling position corruption shows engineering maturity.

- **Shell Pipeline** (`stablerpc-step.sh`, 430 lines): Orchestrates
  extraction, patching, toolkit invocation, building, and gorelease
  verification. Appropriately uses shell for what shell does well
  (git operations, GOPROXY management, process orchestration) while
  delegating code transforms to the Go toolkit.

### 1.3 The GOPROXY Bridge

The type-alias bridge served via file GOPROXY is an inventive solution
to the protobuf type-identity problem. It reduced build errors from 96
to 2 (iteration 5→6) and eventually to 0 (iteration 8). The bridge
solves a real problem: external proto-generated code references
`google.golang.org/grpc` types, but the module under test provides
`go.stablerpc.io/grpc` types. The bridge module serves type aliases
that unify these identities for gorelease's benefit.

Making the bridge version-aware (iteration 8) was the right call —
conditionally defining real interfaces before certain types exist
upstream, while aliasing them afterward.

### 1.4 The Playbook

PLAYBOOK.md is exceptionally thorough. The decision tables (40+ rows
covering functions, interfaces, structs, constants, types, packages)
with technique references provide clear, reviewable rationale for
every stabilization choice. The technique reference section with code
examples drawn from the Go standard library, OTel SDK, and OTel
Collector gives each decision a concrete precedent.

This document alone would be valuable to the Go ecosystem independent
of stablerpc-go.

### 1.5 Supporting Analysis

The evidence base is strong:
- FINDINGS.md: Quantitative `gorelease` analysis of all 102 grpc-go
  version pairs
- SITUATION.md: Well-argued policy document
- EVIDENCE.md, SCORED_REPORT.md: Detailed downstream impact
- CROSSREF.md: Cross-ecosystem precedents (Rust semver-trick, etc.)
- CONNECT.md: Honest comparison with alternatives
- PROTOBUF.md: Analysis of the proto type-identity problem

---

## 2. Current State (Iteration 9 In-Progress)

Iteration 9 is running right now (replay-all.sh at transition ~v1.21.0,
logging to `/tmp/replay-iteration9c.log`). The uncommitted diff shows:

### New Fixes Being Tested

| Fix | Action | Problem Addressed |
|-----|--------|-------------------|
| P | `remove-func` | RegisterChannelz (experimental, 3-version lifespan) |
| Q | `remove-func` | WithChannelzParentID (signature changed twice) |
| — | ServiceConfig.LBPolicy | Signature stabilized to `*string` from v1.2.0 |
| — | `grpclb_compat.go` | Retains Balancer, Address, BalancerConfig, etc. |

### New Toolkit Capabilities

Four new actions added to the runner: `remove-func`, `remove-method`,
`remove-type`, `struct-to-alias` (166 lines of new runner code, plus
59 lines of new toolkit transforms).

### Deferred Items (Explicitly Documented)

| Fix | Issue | Reason for Deferral |
|-----|-------|---------------------|
| O | ChannelzMetric return type changes | Requires channelz compat layer; `ClientConn` implements `channelz.Channel` |
| R | MethodConfig type identity at v1.34.0 | gorelease can't load internal packages from proxy; unexported fields |

These deferrals are well-reasoned. The ChannelzMetric problem is
genuinely hard: the methods exist on `ClientConn` to satisfy an
interface in the `channelz` subpackage, and the return types change
package path when the upstream moved types to `internal/channelz`.
The MethodConfig type-identity problem hits a gorelease limitation.

---

## 3. Risks and Concerns

### 3.1 The Subpackage Tail (Medium Risk)

Iteration 8 showed 60 sub-package incompatible transitions. Iteration 9's
partial results show 17 across 41 completed results, which extrapolates
to roughly 70+ across all 172 transitions — potentially *more* than
iteration 8. This is the long tail of the convergence process.

Many of these will be in early versions (v1.0.5–v1.31.0 range, where
iteration 7 noted all 27 remaining issues lived). The question is whether
the current approach of patch files + instruction-gated AST transforms
scales to cover all of them, or whether new techniques will be needed.

**Recommendation**: After iteration 9 completes, classify remaining
sub-package incompatibles by technique required. If most fall into
already-implemented categories (retain symbol, deprecate, alias), the
path is clear. If novel transform types are needed, that's scope risk.

### 3.2 The gorelease Fidelity Gap (Low-Medium Risk)

The project has already demonstrated that gorelease's output needs
careful validation (iteration 8 added `check-results.sh` and
`detail-results.sh` to catch silent failures). But there's a subtler
concern: the GOPROXY bridge creates an artificial environment for
gorelease that doesn't exactly match what a real consumer would
experience. Type aliases satisfy `go build` and `gorelease`, but they
don't guarantee runtime behavioral equivalence.

The project acknowledges this with the planned "downstream validation
(OTel)" milestone, which is the right mitigation — test against real
code, not just the tool.

### 3.3 The Deferred Items May Be Hard (Medium Risk)

The two deferred problems (ChannelzMetric and MethodConfig type
identity) are both root-package incompatibles. That means even after
iteration 9, the project will have at least 2 root-package breaks
unless these are addressed. They involve interface satisfaction
constraints and gorelease proxy limitations respectively.

ChannelzMetric may require introducing a compatibility type-alias
layer in the `channelz/` package — essentially the same bridge
technique used for protobuf, but applied to an internal API. This
is feasible but would add complexity to the already-sophisticated
proxy setup.

MethodConfig is harder. The struct moves to `internal/serviceconfig`
at v1.34.0 and becomes a type alias. If gorelease can't load internal
packages from the proxy, the alias approach breaks. A potential
workaround: keep the struct definition in the root package and
*not* alias it, instead maintaining it as a separate type that
happens to be structurally identical. This breaks type identity
but preserves API compatibility.

### 3.4 Iteration Cost (Low Risk, Operational)

Each full replay takes time (172 transitions × gorelease per transition).
The replay log shows ~10 minutes per transition, implying ~28 hours per
full replay. The iteration label `9c` suggests multiple sub-runs within
iteration 9. This is manageable but means each hypothesis takes a
significant wall-clock investment to validate.

The isolated replay environment (`/tmp/stablerpc-replay/`) is good
practice — no risk of contaminating the host Go module cache.

### 3.5 Forward Maintenance (Future Risk)

The project design correctly identifies two phases: Phase 1
(convergence with hindsight) and Phase 2 (forward-only). Phase 2
is architecturally simpler — no removals, no type identity changes,
only additive techniques. But it introduces an ongoing maintenance
commitment: every new grpc-go release must be onboarded. The
playbook provides the techniques, but the operational cadence
(who runs it, how quickly, with what testing) is not yet defined.

---

## 4. Coherence Assessment

### Does the theory hold?

**Yes.** The core insight — that grpc-go's API instability can be
absorbed by applying well-known Go compatibility techniques
(sealed interfaces, deprecate-and-retain, const-to-func, companion
interfaces, type aliases) systematically across the entire release
history — is validated by 8 iterations of empirical evidence.

### Does the implementation match the theory?

**Substantially, yes.** The AST toolkit implements the playbook's
techniques as reusable Go code. The YAML instruction file encodes
the "what" while the toolkit provides the "how." The shell pipeline
orchestrates correctly. The GOPROXY bridge handles the protobuf
type-identity problem that the playbook doesn't directly address
(it's an infrastructure problem, not an API evolution problem).

### Is the convergence process converging?

**Yes, but with diminishing returns.** The easy wins (root-package
stability for post-v1.31.0 releases) were achieved early. The
remaining problems (pre-v1.31.0 transitions, channelz, MethodConfig)
are harder per unit of progress. This is expected for any fixed-point
iteration — the last 10% takes disproportionate effort.

### Are there design contradictions?

**One tension, not a contradiction.** The project aims for
"distribution-quality tooling" (`stablerpc-migrate`) but the
current iteration process is heavily human-supervised (the agent
runs, the human reviews). The path from "agent iterating toward
convergence" to "polished CLI tool a user installs with `go install`"
is clear in theory (AGENT_DESIGN.md §"The go vet Model") but hasn't
been walked yet. This is not a design flaw — it's appropriate
sequencing (converge first, package second).

### Is the scope manageable?

**For Phase 1, yes.** The remaining root-package issues (2 after
iteration 9 completes, plus 2 deferred) are tractable. Sub-package
convergence is a larger body of work but composed of familiar
techniques. The downstream validation milestone (testing against real
OTel code) will be revealing — it may surface problems the gorelease
approach doesn't catch.

---

## 5. Specific Observations

### 5.1 The `package grpc` Decision Was Right

Iteration 7's decision to keep `package grpc` (rather than renaming
to `package stablerpc`) eliminated the most expensive AST transform
(1000+ qualifier rewrites per transition) and simplified the entire
pipeline. Module path differentiation (`go.stablerpc.io/grpc` vs
`google.golang.org/grpc`) is sufficient. This was a good course
correction.

*Note: stored memory says "package name should not be 'grpc'" but
iteration 7 reversed this. The memory is stale.*

### 5.2 The Replay Log Shows Healthy Patterns

The iteration 9c log shows the instruction steps activating and
deactivating correctly based on conditions — steps are skipped when
their `file_contains` / `not_file_contains` preconditions aren't
met. This is the self-gating instruction design working as intended.

### 5.3 The LBPolicy Fix Is Clever

The ServiceConfig interface's `LBPolicy()` method was changed from
returning `Balancer` (an interface type that gets removed at v1.30.0)
to returning `*string` — the signature it will eventually have when
the `LB` field changes type. At early versions where the underlying
field is a `Balancer`, the method returns nil. This uses hindsight
to pick the permanent signature from the start, accepting a
behavioral gap (no LB policy returned at early versions) for API
stability. This is a legitimate tradeoff given that the early LB
API was removed entirely upstream.

### 5.4 Results Directory Shows Active Replay

Only 30 gorelease result files exist (from a partial iteration 9 run),
with 41 more generated but uncommitted. The running process is at
transition v1.21.0→v1.21.1, suggesting roughly 60% through the replay.
The git diff shows 140 files changed (old results being replaced by
new ones).

---

## 6. Process Recommendations for the Agent

These recommendations are about how the convergence loop is being
executed, not about grpc-go API specifics.

### 6.1 Stop Running Full Replays to Test Individual Fixes

Iteration 9 is on sub-run "c" — meaning at least three full
172-transition replays within a single iteration. Each replay takes
many hours of wall clock. Meanwhile, the current run (9c) has **21
gorelease analysis failures** cascading from v1.30.0 onward, all
caused by a single patch change (grpclb_compat.go importing the
`naming` package). This cascade was discoverable by testing a single
transition: v1.30.0→v1.30.1.

**Recommendation**: Before launching a full replay, **spot-test the
specific transitions your changes affect**. The agent should:

1. Identify which transitions a fix targets (from the version range
   in the patch directory name or the YAML condition).
2. Run `stablerpc-step.sh` on just those 2–3 transitions.
3. Verify gorelease passes on the spot-check.
4. *Then* launch the full replay.

A 3-transition spot-check takes minutes. A full replay takes hours.
The agent should treat full replays as confirmation runs, not as the
primary debugging loop.

### 6.2 Diff Results Against the Previous Iteration Immediately

Iteration 8 achieved 0 analysis failures. Iteration 9c has 21. This
is a regression, not progress — but the replay log doesn't compare
against the previous baseline. The agent proceeds through all 172
transitions without noticing that it went from 0 failures to 21.

**Recommendation**: After a replay completes (or even mid-replay),
compare the result summary against the previous iteration's known
counts. Any metric that *increases* (failures, root incompatibles)
is a regression signal that should halt the run and trigger diagnosis.

A simple approach: save iteration 8's `check-results.sh` output as
a baseline, and have the replay script (or the agent) compare
against it after every run.

### 6.3 Distinguish Between Two Failure Modes

The 21 failures in iteration 9c are actually two distinct bugs:

- **v1.19.1→v1.20.0 and v1.20.0→v1.20.1** (2 failures): `google.
  golang.org/grpc@v0.0.0-00010101000000-000000000000: invalid
  version`. This is the bridge v0.0.0 require issue — supposedly
  fixed in iteration 8 but apparently regressed.

- **v1.30.0→v1.30.1 through v1.38.1→v1.39.0** (19 failures):
  `go.stablerpc.io/grpc/naming: cannot find module providing
  package`. The new grpclb_compat.go patch imports the `naming`
  subpackage. The build succeeds (naming/ is locally present) but
  gorelease fails (it loads the *base* version from the proxy zip,
  and the naming package can't be resolved there).

These are different problems requiring different fixes. The agent
should diagnose each failure class separately rather than treating
the replay as pass/fail.

### 6.4 Understand the Build ≠ Gorelease Gap

A recurring pattern in iterations 5–9: a change passes `go build`
but fails `gorelease`. This happens because:

- `go build` operates on the local working tree, where patches and
  subpackages are present.
- `gorelease` loads the *base* version from the proxy, in a clean
  module resolution context. Subpackages that exist locally may not
  resolve from the proxy zip. Import paths that work locally may
  fail when gorelease tries to load them independently.

The naming failure in iteration 9c is exactly this pattern. The
`naming/` directory is patched in locally, builds fine, gets
committed — but when gorelease tries to load v1.30.0 from the proxy
to compare against v1.30.1, it can't resolve the naming import from
the zip.

**Recommendation**: After implementing a new patch that introduces
an import dependency on a subpackage (especially one that was
*removed* upstream), verify that the subpackage is resolvable from
the proxy zip — not just from the local build. A targeted gorelease
run on the affected transition will catch this instantly.

### 6.5 Track Sub-Run Cost and Learn from Failures

The iteration naming convention (9a, 9b, 9c) implicitly records
how many full replays were needed. But there's no log of *why* each
sub-run was necessary — what failed in 9a, what was changed for 9b,
what was changed for 9c. This makes it hard to learn from the
iteration pattern.

**Recommendation**: Before launching each sub-run, write a brief
note (even one line in ITERATIONS.md or a scratch file) recording:
- What the previous sub-run revealed
- What was changed in response
- Which transitions the change targets

This creates a debugging journal that helps the agent (and any human
reviewer) understand the cause-and-effect chain within an iteration.

### 6.6 Consider a "Smoke Test" Transition Set

Not all 172 transitions are equally informative. A small set of
~10 transitions that cover the most common failure patterns would
make a useful "smoke test":

- v1.0.5→v1.2.0 (earliest, ServiceConfig introduction)
- v1.7.5→v1.8.0 (LBPolicy type change)
- v1.12.2→v1.13.0 (ChannelzMetric package move)
- v1.19.1→v1.20.0 (bridge activation boundary)
- v1.29.1→v1.30.0 (mass symbol removal)
- v1.33.3→v1.34.0 (MethodConfig type identity)
- v1.45.0→v1.46.0 (WithChannelzParentID change)
- v1.57.2→v1.58.0 (interface method additions)
- v1.65.1→v1.66.0 (SharedBufferPool removal)
- v1.78.0→v1.79.0 (near-latest)

Running these 10 takes ~10 minutes total. If all pass, a full
replay is much more likely to succeed. If any fail, the agent
gets fast feedback.

### 6.7 Don't Let the Replay Swallow Regressions

The current replay-all.sh continues past failures and reports a
summary at the end. This is fine for a final validation run, but
during development it means the agent waits hours to discover that
a change broke everything from v1.30.0 onward. A cascading failure
(where error N causes error N+1) should be caught early.

**Recommendation**: Add an optional `--fail-fast` mode to
replay-all.sh that stops on the first analysis failure. Use this
during development iterations. Use the default (continue) mode for
final validation runs.

### 6.8 General Iteration Hygiene

- **Commit between sub-runs.** The current state (9c running with
  uncommitted changes from 9a/9b) means a crash or machine reboot
  would lose the intermediate changes. Commit with a message like
  "iter 9b: fix X, Y still broken" before launching the next replay.
- **Keep the previous iteration's result files.** The git diff shows
  140 result files changed — old results deleted and new ones not yet
  fully written. If the run fails partway, both old and new results
  are incomplete. Consider writing new results to a separate directory
  (e.g., `results/gorelease-iter9/`) and comparing against the
  previous set.

---

## 7. Content Recommendations

1. **After iteration 9 completes, produce a classification matrix**
   of all remaining sub-package incompatibles: which technique each
   requires, estimated complexity, and whether it needs new toolkit
   capabilities. This will size the remaining Phase 1 work.

2. **Consider whether the 2 deferred root-package items (ChannelzMetric,
   MethodConfig) are acceptable as known breaks** in a v1.0.0 release
   of stablerpc-go, or whether they must be zero. Both affect very
   early versions (v1.12–v1.15 for channelz, v1.33–v1.34 for
   MethodConfig). A pragmatic position: users migrating from grpc-go
   v1.34+ would never encounter either break.

3. **Start downstream validation early.** Even before full convergence,
   testing a single OTel repository (e.g., `opentelemetry-go`) against
   a recent stablerpc-go version (v1.66+, where convergence is
   strongest) would surface real-world issues sooner.

4. **Document the operational model for Phase 2** — who onboards new
   grpc-go releases, what the SLA is, and whether it's automated or
   human-supervised.

---

## 8. Bottom Line

The project has a clear goal (gorelease-verified API stability across
grpc-go's entire v1.x history), a sound architecture (YAML instructions
→ AST toolkit → shell orchestration → gorelease verification), and
empirical evidence of convergence (8 iterations with measurable
improvement). The remaining work is substantial but tractable — there
are no fundamental design flaws or unsolvable problems visible.

The documentation quality is exceptional. PLAYBOOK.md, AGENT_DESIGN.md,
ITERATIONS.md, and SITUATION.md together form a comprehensive,
internally consistent body of work that would be valuable to the Go
ecosystem even if the stabilization effort itself were abandoned.

The plan is coherent. Continue iterating.
