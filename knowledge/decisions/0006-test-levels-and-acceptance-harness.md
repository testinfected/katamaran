---
type: Decision
title: "ADR-0006: Test levels and acceptance harness"
description: "Katamaran is tested at three levels: unit tests, integration tests with envtest, and acceptance tests on a Kind cluster written as Gherkin fixtures and run with Godog, with our own step definitions and cluster setup in just recipes."
tags: [adr, testing, sdd, kubernetes]
generated: { by: agent/claude, at: "2026-12-14T04:13:33Z" }
status: stable
decided: 2026-12-14
---

## Context

Katamaran is a Go operator built on `controller-runtime`
([ADR-0005](0005-controller-runtime.md)). Work is specified feature by
feature, and each acceptance criterion of a spec points to a fixture: an
example in Given/When/Then form that is meant to become the acceptance test
of the step that builds it
([ADR-0002](0002-spec-driven-development-workflow.md)). The fixture format
was an initial idea, not a decision.

Tests run at different levels, each with its trade-off:

- **envtest** runs a real API server and etcd, without nodes or other
  controllers. It is fast and tests the controller's logic against the real
  API, but nothing actually runs: no pods, no Deployments rolling out.
- **A real cluster** runs everything, so a test sees what a user sees. Kind
  runs upstream Kubernetes in Docker, with several nodes or clusters, at a
  chosen Kubernetes version, locally and in CI. k3d is lighter but runs k3s,
  which differs from upstream; minikube is heavier; vcluster gives cheap
  isolated clusters inside a host cluster; KWOK fakes nodes for scale tests.

Several harnesses can drive tests on a real cluster:

- **e2e-framework** (SIG Testing) brings cluster providers, a feature, step
  and assessment model, and its own client. Most of it duplicates `go test`
  and `controller-runtime`, and its test model would sit on top of the
  fixtures, so each scenario would be described twice.
- **Godog**, the Cucumber implementation for Go, runs Gherkin `.feature`
  files: scenarios with Given/When/Then steps, data tables, doc strings,
  scenario outlines and tags. Steps are Go functions matched by expression,
  and the suite runs under `go test`. It is maintained by the Cucumber
  project, and editors support Gherkin.
- **Gauge** runs Markdown specs, but its Go plugin is a community project
  with little activity, and it needs its own runner.
- **A format of our own**, such as Markdown tables, would need a parser and
  step matching that we write and maintain.

## Decision

We will test at three levels:

1. **Unit tests** with `go test`, for domain logic that needs no API server.
2. **Integration tests** with **envtest**, for controllers and webhooks
   against a real API server and etcd.
3. **Acceptance tests** on a real **Kind** cluster, for what a user sees.

Acceptance tests are the spec fixtures, written in **Gherkin** and run with
**Godog**:

- Fixtures are `.feature` files in the spec's `fixtures/` folder: one file
  per story or rule, one scenario per example. Data tables describe
  resources; doc strings carry whole manifests when that reads better.
- The step definitions are ours: Go functions over the `controller-runtime`
  client, with a namespace per scenario, polling until the expected state is
  reached or a timeout, and readable differences on failure. On failure the
  harness dumps the Application, its status, events, owned resources and the
  controller's logs.
- Godog runs under `go test`; tags select scenarios.
- The cluster is set up outside the tests, by `just` recipes: create a Kind
  cluster from a pinned node image, build and load the controller image,
  install the manifests. The tests only read the kubeconfig, so they run on
  any cluster.
- Acceptance tests never run against a cluster that isn't dedicated to them.
- The step definitions live under `test/acceptance`, in one package per
  domain concept, such as `test/acceptance/application`. Each holds the
  `Steps` of its concept, which registers them, and the `examples` that
  read its Gherkin tables: one example per row, with the rules on the
  columns and their conversion. The packages share the state of the
  scenario, such as its namespace, through `test/acceptance/harness`. Steps
  are shared across specs, and the suite reads the fixtures from
  `specs/*/fixtures/`.
- Godog runs in strict mode: an undefined or pending step fails the run.
- A step that checks resources Katamaran must leave alone also checks they
  stay so for two seconds, until Applications report the generation they
  reconciled and steps can wait for it.
- A step that applies an Application records a rejection by the API server
  rather than failing. The next step fails at once with the rejection,
  unless it is the step that checks it, and a scenario that ends with a
  rejection no step checked fails.
- Scenarios not built yet are tagged `@wip` and skipped. The step of
  `tasks.md` that makes a scenario pass removes its tag.
- Katamaran supports the three latest minor releases of Kubernetes, the
  window in which Kubernetes itself ships fixes. The newest is the minor
  version of the `k8s.io/api` module in `go.mod`, which envtest also uses.
- The acceptance tests run on the oldest and the newest supported version,
  each on a Kind node image pinned by digest, the one Kind's release lists
  for that version. A developer's cluster runs the newest.
- Kind runs on Podman ([ADR-0009](0009-images-with-ko-and-podman.md)).

## Consequences

- The fixtures are the acceptance tests: they stay true to the behaviour,
  which keeps the living specs of ADR-0002 honest.
- Gherkin gives every fixture the same structure, and Godog gives parsing,
  step matching, tags, outlines and reporting without code of our own.
- `.feature` files are plain text on GitHub, not rendered as tables;
  reviewing them is done in an editor or in the diff.
- We write and maintain the step library, the waits and the diagnostics.
  Their quality decides how easy failures are to understand.
- Steps must be phrased consistently, using the glossary's terms, or the
  library grows a step for every wording.
- Acceptance tests are slower than envtest: they need Docker, a Kind
  cluster and an image build. Logic is tested at the lower levels, and
  acceptance tests cover what a user sees.
- Several Kind clusters can later back multi-cluster tests, and vcluster or
  KWOK can be added for isolation or scale without changing the tests.
