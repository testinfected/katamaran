---
type: Decision
title: "ADR-0004: API group"
description: "Katamaran's custom resources use its own API group, katamaran.io, rather than KubeVela's core.oam.dev."
tags: [adr, api, kubevela]
generated: { by: agent/claude, at: "2026-12-12T04:30:33Z" }
status: draft
---

## Context

Katamaran's custom resources need an API group. KubeVela uses
`core.oam.dev`. Katamaran is a clean-slate OAM runtime that isn't 100%
compatible with KubeVela, but aims to make the transition from it as easy as
possible ([ADR-0003](0003-clean-slate-oam-runtime.md)).

Sharing `core.oam.dev` would make Katamaran's resources clash with
KubeVela's CRDs in the same cluster, and would suggest a compatibility that
Katamaran doesn't promise.

## Decision

We will use our own API group, `katamaran.io`, for Katamaran's custom
resources, such as `Application`.

## Consequences

- Katamaran's CRDs don't clash with KubeVela's, so both can be installed in
  the same cluster, for example during a migration.
- It is clear which runtime a resource belongs to.
- Moving a KubeVela manifest to Katamaran always changes at least its
  `apiVersion`. Any migration tool or guide has to cover that
  ([ADR-0003](0003-clean-slate-oam-runtime.md)).
- Versions within the group, and whether resources are split into more
  specific groups later, are still open
  ([open questions](../project/open-questions.md)).
