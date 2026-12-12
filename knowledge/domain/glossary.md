---
type: Fact
title: Glossary
description: "The ubiquitous language of Katamaran: each domain term, its meaning, and its name in the code."
tags: [domain, glossary, ubiquitous-language]
generated: { by: agent/claude, at: "2026-12-12T04:30:32Z" }
status: draft
---

The ubiquitous language of Katamaran. A term enters the glossary before it
enters the code, and code uses the term exactly as written here.

| Term | Meaning | In the code |
| --- | --- | --- |
| *Application* | The OAM resource a user writes to describe what to run: its components, traits and policies. | `Application` (not in the code yet) |
| *Platform developer* | A user who builds the platform on Kubernetes: decides which kinds of components, traits and policies are available, and how each runs on the cluster. | — |
| *Application developer* | The end user: deploys their applications on Kubernetes by writing Applications from what the platform offers. | — |
| *Reconciliation* | One pass of the controller that brings the cluster towards the state an Application describes. | — |

**Draft.** OAM terms such as *component*, *trait*,
*policy* and *workflow* are added when a spec first needs them, with the
meaning Katamaran gives them. Their scope is an
[open question](../project/open-questions.md).
