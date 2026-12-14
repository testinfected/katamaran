---
type: Decision
title: "ADR-0007: Write resources with server-side apply"
description: "Katamaran writes the resources of an Application with server-side apply under the field manager katamaran, with the Application as controller owner, never changes a resource it doesn't control, and relies on owner references for deletion."
tags: [adr, reconciliation, kubernetes]
generated: { by: agent/claude, at: "2026-12-14T04:13:33Z" }
status: stable
decided: 2026-12-14
---

## Context

Katamaran turns each component of an Application into Kubernetes resources,
such as a Deployment and a Service
(spec `specs/0001-application-components`). The
controller writes them on every reconciliation, so writing must be
idempotent. Other controllers may also own fields of the same resources,
such as an autoscaler owning `replicas` later.

A resource with the name a component would use may already exist, created by
someone else or by another Application in the same namespace. The spec
requires Katamaran to leave such resources alone.

The ways to write a resource with `controller-runtime`:

- **Create or update**, with `controllerutil.CreateOrUpdate`: read, mutate,
  write the whole object. Simple, but the controller must merge its fields
  with everyone else's, and a field it stops setting stays behind.
- **Server-side apply**: send the desired fields under a field manager; the
  API server merges them and tracks which manager owns which field. A field
  the manager stops sending is removed if no one else owns it.

Deleting what an Application owns can rely on owner references and the
Kubernetes garbage collector, or on a finalizer that deletes explicitly.

## Decision

We will write every resource Katamaran creates with **server-side apply**,
under the field manager `katamaran`, sending the whole desired state of the
fields Katamaran manages.

- Every resource created for an Application has an owner reference to it,
  marked as controller.
- Before applying, Katamaran reads the existing resource. If it exists and
  its controller reference isn't the Application, Katamaran leaves it
  unchanged, logs it and records a `Warning` event on the Application.
- Once ownership is checked, Katamaran forces conflicts, so it takes back
  the fields it manages from other managers.
- Deletion relies on owner references and the garbage collector. Katamaran
  adds no finalizer until something that owner references can't cover needs
  one, such as resources in another namespace or cluster.

## Consequences

- Reconciliation is idempotent, and only the fields Katamaran sets are
  managed by it: other controllers keep their fields.
- When Katamaran stops setting a field, server-side apply removes it, which
  keeps resources in step with the Application.
- A resource Katamaran didn't create is never taken over, even when names
  clash. The conflict must be made visible: the event now, the status with
  spec `0002-application-status`.
- The ownership check and the apply are two requests: a resource created
  between them by someone else is taken over. The window is small, and
  closing it would need a precondition on the apply.
- Deleting an Application deletes what it owns without code of ours.
  Removing resources an Application no longer wants, such as the Service of
  a component whose ports were removed, needs pruning of our own (spec
  `0003-application-lifecycle`).
- Tests must check the field managers and owner references, not only the
  resulting objects.
