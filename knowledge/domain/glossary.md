---
type: Fact
title: Glossary
description: "The ubiquitous language of Katamaran: each domain term, its meaning, and its name in the code."
tags: [domain, glossary, ubiquitous-language]
generated: { by: agent/claude, at: "2026-12-13T03:52:50Z" }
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
| *Component* | One part of an Application that runs on the cluster, such as a service or a worker. It names a component type and gives the values of its parameters. | `Component`, listed in the Application (not in the code yet) |
| *Component type* | What a component is an instance of: its parameters, and the resources it creates on the cluster. Named by the component in its `type` field. | `type` (not in the code yet) |
| *Properties* | The values a component gives to the parameters of its component type, such as `image: nginx:1.27`. The component type declares the parameters; the component gives the properties. | `properties` (not in the code yet) |
| *stateless* | The built-in component type for a long-running container whose replicas are interchangeable. It creates a Deployment, and a Kubernetes Service when ports are given. A component with ports is a server; one without is a worker. | `stateless` (not in the code yet) |

**Draft.** OAM terms such as *trait*, *policy* and
*workflow* are added when a spec first needs them, with the
meaning Katamaran gives them. Their scope is an
[open question](../project/open-questions.md).
