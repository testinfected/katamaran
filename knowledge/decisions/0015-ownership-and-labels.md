---
type: Decision
title: "ADR-0015: Ownership in owner references, selection in fixed labels"
description: "Katamaran knows which resources an Application owns from their controller owner reference, matched by UID, and selects pods with the labels katamaran.io/application and katamaran.io/component only, whose keys and values never change."
tags: [adr, ownership, labels]
generated: { by: agent/claude, at: "2026-12-14T05:20:56Z" }
status: draft
---

## Context

Katamaran creates resources for the components of an Application: a
Deployment, and a Service when there are ports (spec
`0001-application-components`). Two questions about them outlive that spec:
how Katamaran knows which resources an Application owns, and how they are
labelled.

- **Owner references** name the owner by UID, and Kubernetes's garbage
  collector deletes what an owner controls when it goes. Before applying,
  Katamaran checks that the Application is the controller of the existing
  resource, and leaves it alone otherwise
  ([ADR-0007](0007-write-resources-with-server-side-apply.md)). An owner
  reference can't point across namespaces or clusters.
- **Labels** travel with a resource anywhere, but anyone who can edit the
  resource can change them, and they name an owner without its UID.
  KubeVela reads ownership from labels, because it delivers to other
  namespaces and clusters. Generalising its labels to owners other than an
  Application took a second set of labels and five pieces of migration code
  ([KubeVela features](../reference/kubevela-features.md)).
- **A Deployment's selector can't change** once the Deployment exists.
  Changing the labels it selects means deleting and recreating the
  Deployment, and so its pods.
- Spec `0001` decided the labels: `katamaran.io/application` and
  `katamaran.io/component`, the only labels selectors use, plus the
  recommended `app.kubernetes.io/managed-by: katamaran` and
  `app.kubernetes.io/part-of: <application>` for generic tools. That was a
  rule of the spec, not a decision recorded for the long term.

## Decision

We will keep ownership in owner references and selection in labels, and
never let one stand for the other.

- A resource Katamaran creates has its Application as controller owner
  reference. That reference, matched by UID, is what makes a resource the
  Application's, for the ownership check and for deletion.
- `katamaran.io/application` and `katamaran.io/component` are the only
  labels a selector uses, for Deployments and Services alike. Their keys
  and their values, the names of the Application and of the component,
  never change.
- Labels that group resources for people and tools, such as the
  `app.kubernetes.io/*` ones, can be added or changed, as no selector
  depends on them.
- If ownership ever has to cross namespaces or clusters, new labels name
  the owner, beside the selector labels and never instead of them, in an
  ADR of their own.

## Consequences

- Deleting an Application deletes its resources without code of ours, and
  a recreated Application with the same name is never mistaken for the old
  one.
- A label edited by hand can't hand a resource to another Application. A
  removed owner reference makes the resource foreign: Katamaran leaves it
  alone and reports it (spec `0002-application-status`).
- Renaming a selector label, or adding one, would recreate every Deployment
  Katamaran created. This ADR makes that a decision to supersede, not a
  change to slip in.
- Delivering to another namespace or cluster needs a new ADR, for the
  labels or the record that will name the owner there.
