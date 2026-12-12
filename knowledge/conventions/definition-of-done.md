---
type: Process
title: Definition of done
description: "What every step of a spec's tasks.md must meet before it is done: a common list for every step, plus additions for the API, the controller and end-to-end tests. Scaffold, to refine before implementation starts."
tags: [conventions, process, quality, sdd]
generated: { by: agent/claude, at: "2026-12-12T04:49:48Z" }
status: draft
---

A step of a spec's `tasks.md` is done when it meets the common list below,
plus the list for each part of the project it touches
([ADR-0002](../decisions/0002-spec-driven-development-workflow.md)).

**This is a scaffold.** The items are proposals, to be refined before the
first implementation step. Items marked *to decide* need a choice first.

## Every step

- **Every item of the step's "Done when" list** in `tasks.md` has been
  verified, including seeing and testing its result.
- **The acceptance test** driven by the step's fixture passes, and so do all
  the other tests.
- **`just lint` passes**, and so does the Go linter once there is one.
- **The spec, plan and fixtures describe what was built.** Any change to an
  earlier phase is in the same commit and was reported at review.
- **`tasks.md` is current:** the step is `done` in the steps table, and the
  decisions it needed are made.
- **The knowledge bundle is current:** new terms are in the
  [glossary](../domain/glossary.md) before they appear in the code, choices
  that outlive the feature are ADRs, and answered questions are removed from
  [open questions](../project/open-questions.md).
- **No code for a later step**, no dead code, and no `TODO` without a step or
  an open question to point to.
- **The commit follows the [commit conventions](commits.md)** and has been
  reviewed by a person.

## API

- Generated code and manifests, if any, are current.
- New fields are validated and defaulted, and documented so they read well
  in `kubectl explain`.
- Status is reported with standard conditions.
- Example resources show the new fields.
- *To decide:* how API compatibility is checked once a version is released.

## Controller

- Reconciliation is idempotent, and tested against a real API server.
- Created resources have owner references, and secondary resources are
  watched rather than polled.
- The controller is granted only the permissions it uses.
- Log messages follow the Kubernetes style: a capital letter, no final
  period, past tense, the object type named, balanced key-value pairs.
- *To decide:* code coverage target, if any.

## End to end

- A user-visible behaviour has an acceptance test: a Gherkin fixture run by
  Godog on a dedicated Kind cluster, never on a real cluster
  ([ADR-0006](../decisions/0006-test-levels-and-acceptance-harness.md)).
- Controllers and webhooks have integration tests with envtest.
- *To decide:* which Kubernetes versions are supported and tested.
