---
type: Decision
title: "ADR-0008: Validate Applications with the CRD schema"
description: "While every component type is built in, Applications are validated by the CRD schema only, with typed properties and CEL rules; a validating webhook takes over once definitions exist."
tags: [adr, api, validation]
generated: { by: agent/claude, at: "2026-12-14T04:13:33Z" }
status: stable
decided: 2026-12-14
---

## Context

An Application names a component type and gives its properties
([glossary](../domain/glossary.md)). Mistakes in an Application must be
rejected when it is applied, with nothing created
(spec `specs/0001-application-components`).

Milestone M1 has one built-in component type, `stateless`
(`specs/milestones/m1-first-application.md`). Later milestones
bring definitions written by platform developers, whose parameters are only
known at run time.

A mistake can be caught in three places:

- **The CRD schema**: OpenAPI validation and CEL rules, checked by the API
  server with no code of ours. It only knows what is fixed when the CRD is
  generated.
- **A validating webhook**: code of ours called by the API server, which can
  look up definitions. It needs certificates, a Service and high
  availability, and an outage blocks every write of an Application.
- **The status**: the controller reports the mistake after the Application
  is stored. Nothing is rejected.

## Decision

We will validate Applications with the **CRD schema only** while every
component type is built in.

- `properties` is typed in Go for each built-in type, so the schema checks
  each property, and rejects unknown ones under strict field validation.
- Rules the schema can't state with OpenAPI keywords are CEL rules
  (`x-kubernetes-validations`).
- Once definitions exist, `properties` becomes free-form
  (`x-kubernetes-preserve-unknown-fields`) and a **validating webhook**
  checks it against the definition.

## Consequences

- M1 needs no webhook, no certificates and no extra moving parts, and
  validation is tested with envtest against the real CRD.
- `kubectl explain` documents every property of the built-in types.
- A client that doesn't ask for strict field validation gets unknown
  properties pruned with a warning, not rejected. `kubectl` asks for it by
  default, and so do the acceptance steps.
- Typing `properties` per type works for one type. A second built-in type
  needs a union of property types, or brings the webhook forward.
- Moving to the webhook loosens the schema, which doesn't break stored
  Applications. The webhook then owns every check the schema did, and its
  tests must cover them.
