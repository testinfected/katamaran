---
type: Decision
title: "ADR-0003: Clean-slate OAM runtime"
description: "katamaran is written from scratch as an OAM runtime for Kubernetes, not a fork of KubeVela and not 100% compatible with it: it keeps KubeVela's good parts with a much cleaner implementation and a modernized feature set, and makes the transition from KubeVela as easy as the differences allow."
tags: [adr, scope, oam, kubevela]
generated: { by: agent/claude, at: "2026-12-12T03:43:47Z" }
status: draft
---

## Context

katamaran is an OAM runtime for Kubernetes
([project overview](../project/overview.md)). KubeVela is the best-known OAM
runtime, and its source is the main reference for the project.

KubeVela has good ideas worth keeping, but its implementation carries a lot
of history, and its feature set reflects the time it was designed in.
Forking it, or committing to full compatibility, would carry that weight
into katamaran.

## Decision

We will write katamaran as a clean-slate implementation of an OAM runtime:

- We will not fork KubeVela or build on its code. Its source is a reference
  for ideas and behaviour, not a base.
- We will not aim for 100% compatibility with KubeVela. We keep its good
  parts, with a much cleaner implementation, and depart from it where that
  makes the design simpler or more modern.
- We will modernize the feature set rather than reproduce KubeVela's.
- We will make the transition from KubeVela as easy as the differences in
  feature sets allow. Where a feature exists in both, katamaran stays close
  enough to KubeVela that moving an Application or a definition is
  mechanical; where katamaran departs from KubeVela, it says how to move.

## Consequences

- The design is free to be simpler and cleaner, and each feature is chosen
  on its merits rather than inherited.
- Users can't expect every KubeVela manifest, definition or tool to work
  unchanged. Where katamaran departs from KubeVela, the spec of the feature
  says so, and says how to move from KubeVela.
- Ease of transition is a design force: a departure from KubeVela has to be
  worth the cost of migrating to it.
- Deciding which parts of KubeVela are "the good parts", and what
  modernizing means, becomes explicit work: each choice is made in a spec or
  an ADR ([open questions](../project/open-questions.md)).
- Without compatibility as a guide, the API needs its own design, starting
  with its group and versions.

## Open questions

1. **Migration path:** how is the transition made easy: by accepting
   KubeVela manifests and definitions where features overlap, by a
   converter, by a migration guide, or a mix? Do KubeVela and katamaran have
   to run side by side in one cluster during a migration?
