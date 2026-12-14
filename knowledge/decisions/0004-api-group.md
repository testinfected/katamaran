---
type: Decision
title: "ADR-0004: API group"
description: "Kogg's custom resources use its own API group, kogg.io, rather than KubeVela's core.oam.dev."
tags: [adr, api, kubevela]
generated: { by: agent/claude, at: "2026-12-14T05:44:00Z" }
status: draft
---

## Context

Kogg's custom resources need an API group. KubeVela uses
`core.oam.dev`. Kogg is a clean-slate OAM runtime that isn't 100%
compatible with KubeVela, but aims to make the transition from it as easy as
possible ([ADR-0003](0003-clean-slate-oam-runtime.md)).

Sharing `core.oam.dev` would make Kogg's resources clash with
KubeVela's CRDs in the same cluster, and would suggest a compatibility that
Kogg doesn't promise.

An API group is named after a domain its project controls, so that no other
project picks the same group. The project was first named Katamaran, but
`katamaran.io` has belonged to someone else since 2021. Before any release,
it was renamed Kogg, after the cog, the cargo ship of the Hanseatic League,
and `kogg.io` was registered for it on 2026-12-14.

## Decision

We will use our own API group, `kogg.io`, the project's domain, for Kogg's
custom resources, such as `Application`.

## Consequences

- Kogg's CRDs don't clash with KubeVela's, so both can be installed in
  the same cluster, for example during a migration.
- It is clear which runtime a resource belongs to.
- The domain must stay registered: if it lapsed, someone else could publish
  resources in the same group.
- Moving a KubeVela manifest to Kogg always changes at least its
  `apiVersion`. Any migration tool or guide has to cover that
  ([ADR-0003](0003-clean-slate-oam-runtime.md)).
- Versions within the group, and whether resources are split into more
  specific groups later, are still open
  ([open questions](../project/open-questions.md)).
