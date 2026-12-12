---
type: Process
title: Maintaining the knowledge bundle
description: "How to read and change the knowledge bundle: edit through okf so the log and indexes stay in sync, keep links inside the bundle, wrap prose, keep open questions current, and run just lint before committing."
tags: [conventions, knowledge, okf]
generated: { by: agent/claude, at: "2026-12-12T04:30:33Z" }
status: stable
---

The knowledge bundle in `knowledge/` is an OKF v0.3 bundle. It holds what
stays true about the project: the [project overview](../project/overview.md),
the domain, starting with the [glossary](../domain/glossary.md), the
decisions, written per the [ADR convention](../decisions/adr-convention.md),
reference material on prior art, such as
[KubeVela features](../reference/kubevela-features.md), and these
conventions. Reference concepts are dated snapshots: say when and from what
sources they were written. Work in progress lives in `specs/`
([ADR-0002](../decisions/0002-spec-driven-development-workflow.md)).

## Reading

- Start at the bundle's `index.md`, then each section's `index.md`.
- Agents read the bundle through the **okf-memory** MCP server, configured in
  `.mcp.json` (`okf mcp knowledge`). People and scripts use the `okf` command.
- `okf search --filter type=Decision` lists the ADRs, and
  `okf search --filter status=stable` the concepts in force.

## Changing

- **Create and update concepts with okf** (`okf_create` and `okf_update`, or
  `okf create` and `okf update`), so `log.md` and the `index.md` files stay in
  sync. Give each change a short `change_note`; it goes into `log.md`.
- **After editing a concept by hand**, call `okf_update` on it with a
  `change_note` and no other field, so the change is logged.
- Don't edit `log.md` or the `index.md` files by hand, except to fix the log
  as described below.
- **Known okf bug:** the first entry of a new day is written above the
  `# Log` heading of `log.md`, without a blank line under the date heading.
  Move the new date section under `# Log`, then run
  `rumdl fmt knowledge/log.md`.
- Decisions follow the [ADR convention](../decisions/adr-convention.md).

## Writing

- Prose is in English. Domain terms are used as defined in the
  [glossary](../domain/glossary.md).
- The product is **Katamaran**, with a capital K. Lowercase `katamaran` is
  only for code and names, such as the Go module, the `katamaran.io` API
  group or a `katamaran` command, written in code formatting.
- **Links stay inside the bundle.** `okf validate` rejects a link that leaves
  `knowledge/`. Write paths to other parts of the repo in code formatting
  instead, for example `specs/roadmap.md`.
- **Link to concepts, not to navigation files.** okf treats `index.md`,
  `log.md` and `AGENTS.md` as navigation, and reports a link to one of them
  from a concept as broken.
- Lines are wrapped at 80 columns. `rumdl fmt` reflows a file; `index.md` and
  `log.md` are exempt, because okf rewrites them line by line.
- When a change affects other concepts or ADRs, update them in the same
  commit so the bundle stays consistent.

## Open questions

- Questions about the project are collected in
  [open questions](../project/open-questions.md).
- When a question is answered: update the concept it links to, record an ADR
  if it settles a design choice, and remove the question.
- Questions specific to a proposed ADR stay in that ADR's `## Open questions`
  section, and are linked from the project list when they block other work.

## Checking

Run `just lint` before every commit. It runs `okf validate knowledge --strict`
and `rumdl check knowledge`, and must pass. Run it on its own, not piped
into another command, which would hide a failure.
