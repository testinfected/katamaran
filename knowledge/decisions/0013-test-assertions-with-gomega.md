---
type: Decision
title: "ADR-0013: Test assertions with Gomega"
description: "Tests use Gomega without Ginkgo for assertions and waits, through NewWithT in go test and a fail handler in Godog steps, with go-cmp for struct diffs and helpers of our own on top."
tags: [adr, testing]
generated: { by: agent/claude, at: "2026-12-13T17:53:15Z" }
status: draft
---

## Context

Katamaran is tested with `go test` at three levels: unit tests, integration
tests with envtest, and acceptance tests whose Gherkin fixtures are run by
Godog ([ADR-0006](0006-test-levels-and-acceptance-harness.md)). Tests
written with the standard library alone are verbose, and envtest tests and
acceptance steps mostly wait for the cluster to reach a state: polling with
a timeout and a readable failure.

The options considered:

- **Gomega**, used without Ginkgo: matchers (`Expect(x).To(Equal(y))`),
  `Eventually` and `Consistently` for polling, and failure messages that
  show both values. It works with `go test` through `NewWithT`, and with any
  framework through a fail handler, Godog steps included. It is the usual
  tool of the `controller-runtime` ecosystem.
- **testify**, the most widely used assertion library, with a basic
  `Eventually` and weaker diffs.
- **go-cmp**, which gives precise diffs of structs, as a complement.
- **Ginkgo**, the BDD framework Gomega comes with: a second BDD layer next to
  the Gherkin fixtures, nested closures instead of the structure of
  `go test`, and its own CLI for its best features.
- **A thin layer of our own**, which would rebuild what Gomega offers.

`gotestsum` already runs the tests for `just test`, printing each test as a
sentence made from its name.

## Decision

We will write assertions and waits with **Gomega, without Ginkgo**:

- Unit and envtest tests use `gomega.NewWithT(t)`; waits use `Eventually`
  and `Consistently` rather than loops of our own.
- Godog steps use a Gomega whose fail handler turns a failed match into the
  step's error.
- go-cmp is added when a struct diff reads better than a matcher.
- Helpers of our own, named in the glossary's terms, sit on top where they
  make a test read as its behaviour.
- Tests stay plain `go test` tests, run by `gotestsum`, and Ginkgo isn't
  used.

## Consequences

- Assertions read as sentences, and waits are one expression with a
  timeout and a polling interval.
- Failure messages show the expected and actual values without code of our
  own.
- One more test dependency, and a matcher vocabulary to learn.
- Gomega's global functions need a fail handler: tests use `NewWithT`
  rather than the global `Expect`, so they stay independent.
- If envtest suites grow into many ordered scenarios with shared setup,
  Ginkgo can be reconsidered; most of that should be acceptance scenarios.
