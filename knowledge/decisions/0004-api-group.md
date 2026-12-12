---
type: Decision
title: "ADR-0004: API group"
description: "katamaran's custom resources use its own API group, katamaran.io, rather than KubeVela's core.oam.dev."
tags: [adr, api, kubevela]
generated: { by: agent/claude, at: "2026-12-12T03:48:51Z" }
status: draft
---

## Context

katamaran's custom resources need an API group. KubeVela uses
`core.oam.dev`. katamaran is a clean-slate OAM runtime that isn't 100%
compatible with KubeVela, but aims to make the transition from it as easy as
possible ([ADR-0003](0003-clean-slate-oam-runtime.md)).

Sharing `core.oam.dev` would make katamaran's resources clash with
KubeVela's CRDs in the same cluster, and would suggest a compatibility that
katamaran doesn't promise.

## Decision

We will use our own API group, `katamaran.io`, for katamaran's custom
resources, such as `Application`.

## Consequences

- katamaran's CRDs don't clash with KubeVela's, so both can be installed in
  the same cluster, for example during a migration.
- It is clear which runtime a resource belongs to.
- Moving a KubeVela manifest to katamaran always changes at least its
  `apiVersion`. Any migration tool or guide has to cover that
  ([ADR-0003](0003-clean-slate-oam-runtime.md)).
- Versions within the group, and whether resources are split into more
  specific groups later, are still open
  ([open questions](../project/open-questions.md)).
