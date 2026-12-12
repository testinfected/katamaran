---
type: Decision
title: "ADR-0001: Record architecture decisions"
description: We record architecturally significant decisions as Nygard-style ADRs stored as OKF Decision concepts in the knowledge bundle.
tags: [adr, decisions, process]
generated: { by: agent/claude, at: "2026-12-12T02:44:17Z" }
status: stable
decided: "2026-12-11"
---

## Context

katamaran is at its start. Choices about its API, its reconciliation model,
its relation to KubeVela and its distribution all lie ahead, and several
depend on [open questions](../project/open-questions.md).

The project keeps its knowledge in an OKF bundle that both people and agents
read through the `okf-memory` MCP server. Decisions recorded elsewhere, or not
at all, would be invisible to the agents and lost to the people who join
later.

## Decision

We will record every architecturally significant decision as an Architecture
Decision Record in Michael Nygard's format, stored as an OKF `Decision` concept
under `decisions/`, following the [ADR convention](adr-convention.md).

## Consequences

- Decisions are searchable and linked to the concepts they affect.
- Agents see them through the same `okf-memory` tools as the rest of the
  knowledge.
- Writing an ADR becomes part of making a decision. A short ADR is better than
  none.
- An accepted ADR is immutable. Changing course means writing a superseding
  ADR, which keeps the history visible.
