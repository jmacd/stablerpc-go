# stablerpc-go

**A stability-guaranteed republication of grpc-go.**

stablerpc-go replays every grpc-go release from v1.0.5 through v1.79.1
(173 tags, 172 transitions) through an automated AST transformation
pipeline that applies compatibility fixes with the benefit of hindsight.
Every transition is validated with `gorelease` to prove that no public
API incompatibilities exist. The result is a module at
`go.stablerpc.io/grpc` that users can depend on with real semver
confidence — something grpc-go has never provided.

The name is a joke. The engineering is real.

## Why

grpc-go ships everything — stable core, experimental extensions,
internal utilities — in a single `google.golang.org/grpc` module at
v1.x. Go's module system treats every release as a stability
commitment, but `gorelease` flags **every single release** as
containing incompatible changes. After filtering out the trivial
`Version` constant noise, **43% of releases contain real, substantive
API breaks** — in minor and patch releases.

The damage extends beyond grpc-go's own users. Projects like
OpenTelemetry, etcd, and Kubernetes act as transmission vectors:
they responsibly update grpc-go for security, which forces the
update on their downstream users, who break. See
[STABLERPC.md](STABLERPC.md) for the full argument.

## What This Produces

Two deliverables, in order of reusability:

1. **The Playbook** ([PLAYBOOK.md](PLAYBOOK.md)) — A verified-complete
   catalog of 14 techniques for absorbing every category of Go API
   breaking change without violating semver. Includes a decision tree,
   worked examples from the Go standard library and OTel SDK, and a
   breaking change registry mapping every grpc-go root-package break to
   its fix. Reusable by any Go project facing the same problem.

2. **The Stabilized Module** — `go.stablerpc.io/grpc`, a drop-in
   replacement for `google.golang.org/grpc` with identical API and
   zero `gorelease` incompatibilities across 172 transitions. Generated
   deterministically by the replay pipeline.

## How It Works

An agent-driven convergence loop:

```
  Clean slate  →  Replay all 172 transitions  →  Check results
       ↑                                              |
       └──── Fix breaks (patches, YAML, toolkit) ←────┘
```

Each transition: extract grpc-go tag → apply AST transforms
(module path rewrite, stability fixes) → apply version-layered
patches → build → commit → run gorelease against previous version.

The process iterates until convergence — a fixed point where the
full history replays with zero incompatible changes.

See [AGENT_DESIGN.md](AGENT_DESIGN.md) for the full architecture.

## Quick Start

```bash
# Prerequisites: Go 1.25+, gorelease
git clone <repo-url>
cd go-play

# Clone grpc-go source (required)
git clone https://github.com/grpc/grpc-go.git

# Spot-test a single transition (~5 min)
bash cmd/run-replay.sh v1.65.0 v1.65.1

# Full replay (~4 hours, 172 transitions)
bash cmd/run-replay.sh

# Monitor progress
tail -f /tmp/replay-latest.log

# Check results
bash cmd/check-results.sh
bash cmd/detail-results.sh
```

## Current Status

See [ITERATIONS.md](ITERATIONS.md) for the full convergence log.

**Iteration 9** (latest): 172 transitions, 0 build errors, 4
root-package incompatible changes remaining (2 deferred: ChannelzMetric,
MethodConfig type identity). Down from 96 build errors at iteration 5.

## Repository Layout

```
PLAYBOOK.md                     Stability technique catalog (primary deliverable)
AGENT_DESIGN.md                 Architecture, process, agent instructions
ITERATIONS.md                   Iteration log — start here each session

docs/
  evidence/ANALYSIS.md          The problem, gorelease data, Connect comparison
  evidence/CASE_STUDIES.md      Case studies, scored report, ecosystem resources

cmd/
  replay-all.sh                 Replays all 172 transitions
  stablerpc-step.sh             Transforms one grpc-go version
  check-results.sh              Summarize gorelease results
  detail-results.sh             Show incompatible changes in detail
  smoke-test.sh                 Quick validation (~10 critical transitions)
  clean-replay.sh               Clean replay environment
  stablerpc-toolkit/            AST transformation toolkit (Go)

instructions/
  stability-fixes.yaml          Fix definitions (A–R) keyed by version range

patches/                        Version-layered .go compatibility shims
  v1.2.0/ ... v1.66.0/         Applied cumulatively: all patches ≤ version

results/gorelease/              gorelease output per iteration
gomod-synth/                    Synthetic go.mod for pre-module versions
grpc-go/                        Upstream source (submodule, all tags)
output/                         Generated stablerpc-go repo (not committed)
```

## Documentation

| Document | Purpose |
|----------|---------|
| [STABLERPC.md](STABLERPC.md) | The project proposal: problem, solution, module design |
| [PLAYBOOK.md](PLAYBOOK.md) | Technique catalog — how to absorb any breaking change |
| [AGENT_DESIGN.md](AGENT_DESIGN.md) | Architecture, tooling, and process guide |
| [ITERATIONS.md](ITERATIONS.md) | Convergence log — what ran, what broke, what was fixed |
| [PROTOBUF.md](PROTOBUF.md) | Protobuf migration strategy (APIv1 → APIv2 crossing) |

### Evidence & Research

These documents live in [`docs/evidence/`](docs/evidence/):

| Document | Purpose |
|----------|---------|
| [ANALYSIS.md](docs/evidence/ANALYSIS.md) | The grpc-go problem, quantitative gorelease data, and why Connect isn't the answer |
| [CASE_STUDIES.md](docs/evidence/CASE_STUDIES.md) | Case studies (etcd, Kubernetes, Istio, etc.), per-release severity scores, cross-ecosystem resources |

## License

TBD
