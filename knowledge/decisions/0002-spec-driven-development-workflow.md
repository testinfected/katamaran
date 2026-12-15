---
type: Decision
title: "ADR-0002: Spec-driven development workflow"
description: "Work is specified per feature under specs/NNNN-slug/ with spec.md (stories), plan.md (design), Gherkin example fixtures run as acceptance tests, and tasks.md, kept up to date as the feature evolves, each phase and step one commit reviewed by a person."
tags: [adr, process, specs, sdd, workflow]
generated: { by: agent/mcp, at: "2026-12-15T23:54:49Z" }
status: draft
---

## Context

We want a spec-driven development (SDD) workflow. Each unit of work should go
from user stories to design to human-readable acceptance examples, and then to
a task breakdown that drives implementation. Agents (Claude) and people both
need to read and act on these artefacts.

What already exists:

- The knowledge bundle holds what stays true: the
  [project overview](../project/overview.md), the domain, starting with the
  [glossary](../domain/glossary.md), and decisions (ADRs). Much of the scope
  is still [open questions](../project/open-questions.md).
- There is no code yet, and the way the operator is built is still to be
  chosen.
- No tracker is chosen for the work.

Splitting what stays true (knowledge) from units of change (specs) keeps the
knowledge bundle stable. Specs link to concepts rather than copying their
definitions.

## Decision

We will keep specs under `specs/`, one numbered folder per feature, following
this layout:

```text
specs/
  README.md                    # the workflow, once agreed
  roadmap.md                   # milestones in order, with status and target
  milestones/
    m1-first-application.md    # goal, scope, specs, release points
  templates/                   # spec.md, plan.md, fixture.feature, tasks.md, milestone.md
  0001-application-components/
    spec.md                    # why + user stories + acceptance criteria
    plan.md                    # how: API, reconciliation, resources; links ADRs
    fixtures/
      deploy-components.feature # one file per rule/story, one scenario per example
      report-status.feature
    tasks.md                   # ordered decomposition, synced one-way
```

### Folders

One folder per feature, numbered like ADRs, for example
`0001-application-components` or `0002-application-status`. A feature groups
a few related user stories; it isn't one folder per story. Each feature has
its own spec: a milestone usually spans several specs.

### Living specs

A spec describes the feature **as it currently behaves**, not one change to
it. We revisit and iterate on features, so the spec evolves with them:

- When we come back to a feature, we update its existing spec: stories,
  fixtures and `plan.md` are changed to describe the new behaviour, and the
  new work is added to `tasks.md`.
- The status goes back from `done` to `in-progress` while the iteration is
  under way.
- Fixtures always describe the current behaviour, so the whole set stays a
  valid regression suite.
- The history of a spec is in git, not in the spec itself.

### Milestones and roadmap

A **milestone** is a release that groups several specs.

- `specs/roadmap.md` lists the milestones in order, with their goal, status
  and target date.
- Each milestone has a file in `specs/milestones/`: its goal, its scope as a
  user sees it, the specs it contains, its release points and what it leaves
  out.
- Its frontmatter carries a `status` (`planned` → `in-progress` → `done`), a
  target date and the estimate.
- A milestone is `done` when all its specs are. It is then closed: later
  changes to its features, which stay living specs, belong to a later
  milestone.

### `spec.md`

- **Frontmatter:** a `status` field: `draft` → `in-progress` → `done`. A spec
  is `in-progress` from its first implementation step.
- **Goal:** which objective of the project the feature serves.
- **Stories:** in the form *"As an application developer, I want… so that…"*,
  or *"As a platform developer…"*, naming one of the users in the
  [glossary](../domain/glossary.md).
- **Rules:** links to the concepts and ADRs in the bundle that constrain it.
- **Acceptance criteria:** each criterion points to a fixture.
- **Out of scope and open questions.**

### `fixtures/*.feature`

Specification by example, in Gherkin: scenarios with Given/When/Then steps,
data tables and doc strings, readable by a person and run as the acceptance
tests ([ADR-0006](0006-test-levels-and-acceptance-harness.md)). For example:

```gherkin
Feature: Deploy components

  Scenario: A component of an Application becomes a Deployment
    Given the Application "shop" in namespace "demo" with the components:
      | component | type       | image      | replicas |
      | web       | webservice | nginx:1.27 | 2        |
    When the Application is reconciled
    Then the namespace "demo" contains the Deployments:
      | name | image      | replicas | owner            |
      | web  | nginx:1.27 | 2        | Application/shop |
```

### `plan.md`

- The API changes: types, validation and defaulting, status conditions.
- The reconciliation flow: what the controller reads, creates, updates and
  deletes, its owned and watched resources, finalizers and RBAC.
- Integration points with other controllers or external systems.

Any choice that outlives the feature becomes an ADR in `knowledge/decisions/`.
`plan.md` links to it rather than arguing it again.

### `tasks.md`

`tasks.md` breaks the feature into steps. Its sections are, in this order:

1. **Rules:** the rules every step follows, listed below, and the
   definition of done.
2. **Decisions to make:** a table of the choices still open, each with a
   proposal and the step that needs it.
3. **Steps:** a table of the steps in order, with their status (`todo`,
   `in-progress`, `done`).
4. **One section per step**, detailed enough for an agent to pick up the
   step without further explanation:
   - **Covers:** the stories, rules and acceptance criteria of the spec it
     covers, with their fixtures.
   - **Changes:** what it changes, in every layer it goes through, and in
     the spec, the plan or the bundle when it affects them.
   - **Done when:** a checklist of what shows the step is done, including
     how to see and test its result.
   - Its dependencies, and any sub-steps as nested checkboxes.

A step is `done` only when **every item of its "Done when" list has been
verified**, and it meets the definition of done.

**Step 0 is `tasks.md` itself**: writing the breakdown is the step's
commit.

Every step follows these rules:

- **It is a vertical slice** that moves the feature towards its goal. It
  goes through every layer it needs, from the API to the reconciled
  resources and the status, and its result can be seen and tested. A step
  never isolates one technical layer, such as an API field that nothing
  reconciles.
- **It is small:** one commit, or one short series of commits for a bigger
  step, one per sub-step.
- **It doesn't add code for a later step.** It may shape its code so a later
  step fits in easily: read ahead in the list of steps to guide design
  choices, but build only what this step needs.
- **It updates the knowledge bundle** with what it changes or teaches us.
- **It meets the definition of done.**

When a step must not be released alone, for example because it adds a
dependency without its fallback, `tasks.md` says so in the step's section.

The first steps start with a walking skeleton. The last step closes the
feature (see Flow below).

The repo is the source of truth. If a tracker is chosen, a `just` recipe
pushes the steps to it **one way**.

### Definition of done

Every step meets the [definition of done](../conventions/definition-of-done.md):
a common list, plus additions for each part of the project the step touches.
It is a scaffold for now, and **must be refined before the first
implementation step** of any feature.

### Flow

The workflow walks a person through the thinking in order: what and why,
then how, then the steps to get there. It guides the thinking; it doesn't
lock it.

1. **What and why:** `spec.md` and its fixtures, written together, because
   writing the examples is what clarifies the stories.
2. **How:** `plan.md`, with new ADRs extracted and new terms added to the
   [glossary](../domain/glossary.md) before they reach the code.
3. **Steps:** `tasks.md`, which is step 0, then synced to the tracker if
   there is one.
4. **Implementation:** one step of `tasks.md` at a time, outside-in. The first
   test of a step is the acceptance test driven by its fixture. At the start
   of each step, the agent asks whether to do the whole step then one
   review, or [one test at a time](../conventions/test-driven-steps.md).

The last step closes the feature: all fixtures pass, the spec moves to
`done`, and what we learned flows back into `knowledge/`. Domain concepts go
from `draft` to `stable`, and open questions are answered.

### Review, not gates

- **Each phase and each step is one commit.** Writing the spec is a commit,
  the plan is another, the task breakdown (step 0) another, then each step
  of `tasks.md` is its own commit. Sub-steps are usually done within their
  step's commit; a bigger step may commit each sub-step separately, with the
  same review after each, but this isn't required.
- **The agent stops after each commit and asks a person to review it.** It
  starts the next phase or step only when the person says to continue.
- **There is no approval gate between phases.** Review is where the person
  shapes the work, not a sign-off that a phase is finished.
- **No phase is frozen.** A later phase can change an earlier one:
  - the plan can uncover new requirements, so the spec changes;
  - a step can change or clarify the plan, or add or remove parts of the
    spec, its fixtures or the remaining steps.
- **Such a change goes into the same commit** as the work that caused it,
  together with any update to the knowledge bundle, so every commit leaves
  the spec, the plan, the tasks and the bundle consistent with each other.
- **The agent tells the person about it** when asking for review: what
  changed in an earlier phase, and why.

### Work outside a step

Not every change is a step of a spec. Bug fixes, build, CI and tooling
changes, dependency updates, documentation and small refactors need no spec
step. They still follow the rest of the process: one commit each, the
[commit conventions](../conventions/commits.md), the parts of the
[definition of done](../conventions/definition-of-done.md) they touch, a
review by a person, and an ADR for any choice that outlives the change.

**Specs stay true all the same.** A change that alters how a feature
behaves updates its spec, plan and fixtures in the same commit, so the living
spec still describes the feature as it behaves. Its status doesn't change.

## Consequences

- Each feature has one place for its why (spec), how (plan), proof
  (fixtures) and work (tasks), and every artefact can be reviewed in git.
- Examples written as tables of resources can be read and checked before any
  code exists, and they double as acceptance tests.
- A person reviews every phase and every step, so an agent never runs ahead
  of what the person has seen. The cost is a stop after each commit.
- Because no phase is frozen, the spec and plan stay true to what was built.
  In exchange, a step's commit can touch the spec, the plan and the bundle as
  well as the code, and the reviewer has to look at all of it.
- The roadmap and milestones sit next to the specs they group and link to
  them directly.
- Living specs always read as the current behaviour of the feature. Why it
  changed, and when, has to be found in git history and commit messages.
- The knowledge bundle stays the single source for domain definitions and
  decisions. Specs must link to it, not paraphrase it, or the two will drift.
- If a tracker is used, one-way sync keeps the repo authoritative. Changes
  made directly on the tracker are overwritten, so the team must edit tasks
  in git.

## Open questions

1. **Tracker:** do we sync steps to a tracker at all, and which one? If so,
   one card per spec with its steps as a checklist, or one card per step?
2. **Numbering:** should a spec be numbered when it's created, or only once
   its first phase is committed, so ideas still in triage don't take up
   numbers?
3. **Definition of done:** which of the proposals in the
   [definition of done](../conventions/definition-of-done.md) do we keep, and
   what do we decide for the items marked *to decide*? This must be answered
   before the first implementation step.
4. **Specs found from the code:** should each spec have a pointer concept in
   the bundle, with `code_refs` on the code in its area, so
   `okf search --for-path` shows the spec before that code is changed? Not
   while there are only a few specs; to revisit as they grow.
