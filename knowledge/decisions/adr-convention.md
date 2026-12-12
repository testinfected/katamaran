---
type: Process
title: ADR convention (Nygard style for OKF)
description: "How architecture decisions are recorded in this bundle: one Decision concept per ADR with Nygard's Context, Decision and Consequences sections, and the ADR status kept only in OKF frontmatter."
tags: [adr, decisions, convention]
generated: { by: agent/claude, at: "2026-12-12T02:44:06Z" }
status: stable
---

Architecture decision records follow
[Michael Nygard's format](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions),
adapted to OKF. The reason for keeping them is in
[ADR-0001](0001-record-architecture-decisions.md).

## Where and how

- One ADR = one OKF concept of `type: Decision` under `decisions/`.
- Concept id: `decisions/NNNN-kebab-title`, numbered sequentially from `0001`,
  never reused.
- Title: `ADR-NNNN: <short noun phrase>`, for example
  `ADR-0002: Spec-driven development workflow`.
- `description`: the decision itself, in one sentence.
- Tags: always `adr`, plus the topic, such as `process`, `api` or
  `security`.
- Create and change ADRs with `okf create` and `okf update`, so `log.md`
  and the indexes stay in sync.

## Lifecycle

The status lives **only in the frontmatter**, where OKF validates it. The body
has no Status section.

| ADR status | Frontmatter | Meaning |
| --- | --- | --- |
| Proposed | `status: draft` | Written, not yet agreed |
| Accepted | `status: stable`, `decided: YYYY-MM-DD` | In force |
| Deprecated | `status: deprecated` | No longer applies, nothing replaces it |
| Superseded | `status: deprecated`, `superseded_by: decisions/NNNN-title` | Replaced by a newer ADR |

`superseded_by` is a native OKF field. `okf validate` reports an error when its
target concept doesn't exist, and a warning when it is set on a concept that
isn't `deprecated`. `decided` is a project-specific key: OKF keeps it through
updates and `okf search --filter` can filter on it.

`okf search --filter type=Decision` lists every ADR, and
`okf search --filter status=stable` lists the concepts in force.

## Rules

- Once an ADR is accepted, its Context, Decision and Consequences are never
  rewritten. To change a decision, write a new ADR that supersedes it.
- The superseding ADR explains in its Context which ADR it replaces and why,
  with a link. The old ADR gets `status: deprecated` and `superseded_by`
  pointing at the new one.
- Accepting an ADR: `okf update <id> --status stable`, then add `decided` to
  the frontmatter by hand, because `okf update` doesn't set custom keys.
- While an ADR is Proposed, it may end with an `## Open questions` section
  listing what must be settled before acceptance. The questions are resolved
  into Context, Decision or Consequences, and the section is removed, when the
  ADR is accepted.
- Fixing typos and adding links is fine at any time.

## Template

Frontmatter, on top of what `okf create` generates:

```yaml
type: Decision
title: "ADR-NNNN: Short noun phrase"
description: The decision itself, in one sentence.
tags: [adr, topic]
status: draft            # stable once accepted, deprecated once retired
decided: YYYY-MM-DD      # set when accepted
superseded_by: decisions/NNNN-title   # only when superseded
```

Body:

```markdown
## Context

The forces at play: technical, business, client, team. Facts, not the
decision. Link the domain concepts, business rules and open questions
involved. When superseding, name and link the ADR being replaced.

## Decision

"We will …", in full sentences and the active voice.

## Consequences

What becomes easier and what becomes harder, positive and negative, including
follow-up work and the ADRs or questions this opens.
```

The departure from Nygard's format is that his Status section moves into the
frontmatter, where OKF can validate it. Context, Decision and Consequences are
kept as he wrote them, with Context also linking the related concepts.
