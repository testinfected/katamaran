---
type: Process
title: Commits and pushing
description: "Commit messages follow Conventional Commits, checked by Vale; each spec phase and each task step is one reviewed commit; nothing is pushed without being asked."
tags: [conventions, git, commits, review]
generated: { by: agent/mcp, at: "2026-12-15T23:54:49Z" }
status: stable
---

## Messages

- Messages follow **Conventional Commits**: `type(scope): subject`. The Vale
  configuration in `.vale.ini` checks them with its `Conventional` style.
- The **type** says what kind of change it is: `docs`, `feat`, `fix`, `test`,
  `refactor`, `build`, `ci` or `chore`.
- The **scope** names the area changed: `knowledge` for the bundle, `specs`
  for the roadmap and specs. Scopes for the code are added as it arrives, for
  example `api` or `controller`. A change across several areas has no
  scope.
- The **subject** is short, lowercase and has no final period, for example
  `docs(knowledge): propose ADR-0003 api group`.
- The **body** says what changed and why, wrapped at 72 columns.
- A commit written by an agent ends with a `Co-Authored-By` line naming it.

## Size and review

- **Each phase of a spec and each step of its `tasks.md` is one commit**
  ([ADR-0002](../decisions/0002-spec-driven-development-workflow.md)). The
  subject says the intention of the phase or step, for example:
  - `docs(specs): draft spec 0002 application status`
  - `docs(specs): plan spec 0002 application status`
  - `docs(specs): break spec 0002 down into tasks`
  - `feat: report whether an Application and its components are ready`
- A commit that changes an earlier phase, for example a step that clarifies
  the spec or the plan, includes that change and any update to the knowledge
  bundle.
- An agent **stops after each commit**, asks a person to review it, says what
  it changed in earlier phases, and starts the next phase or step only when
  the person says to continue.
- Every commit passes `just lint`, and the tests once there is code
  ([knowledge bundle](knowledge-bundle.md)).

## Pushing and history

- **Nothing is pushed without being asked.** Commits stay local until a
  person asks for them to be pushed.
- A commit that hasn't been pushed may be amended or dropped. A pushed commit
  is never rewritten.
