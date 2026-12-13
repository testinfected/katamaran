---
type: Fact
title: Open questions
description: "Questions about Katamaran's purpose, scope, API, implementation and delivery that are not settled yet."
tags: [project, questions]
generated: { by: agent/claude, at: "2026-12-13T05:48:58Z" }
status: draft
---

Questions about Katamaran that are not settled yet. When one is answered,
the concept it concerns is updated, an ADR is recorded if it settles a design
choice, and the question is removed
([maintaining the bundle](../conventions/knowledge-bundle.md)).

## Purpose and scope

1. **Traits and policies:** the core is an Application made of components;
   traits are most probably kept, and policies probably ([scope](overview.md)).
   What confirms them, and which traits and policies come first? KubeVela's
   built-ins are listed in
   [KubeVela features](../reference/kubevela-features.md). Multi-cluster
   delivery and workflow steps are left for later, if ever.
2. **Modernizing:** what else does modernizing the feature set mean in
   practice: which features change, which are new, which are dropped?
   Versioning and composition are already being considered
   ([scope](overview.md)).

## Versioning

1. **What is versioned:** the kinds of components and traits only, or
   policies too?
2. **Pinning:** versions are semantic ([scope](overview.md)). Does an
   Application pin an exact version, a range such as `^1.2`, or default to
   the latest? What happens to running Applications when a platform
   developer publishes a new version that matches their range?
3. **Lifecycle:** can a version be deprecated or removed while Applications
   still use it, and how is an Application moved to a newer version?

## CUE

1. **Scope of CUE:** is CUE used for every kind of definition (components,
   traits, policies), and is it the only way to write one, or can a
   definition also be plain Kubernetes templates or Go code?
2. **Template shape:** templates get a cleaner shape than KubeVela's
   (`parameter`, `output`, `outputs`, `context`, `patch`)
   ([scope](overview.md)). What does it look like, and what in KubeVela's
   shape does it fix?
3. **Converter:** is a converter from KubeVela definitions to the new shape
   worth building, and when?
4. **CUE in Applications:** do application developers ever write CUE, or
   only plain YAML values checked against a definition's CUE schema?

## Composition

1. **Who composes:** does a platform developer define a component kind made
   of others, does an application developer compose components inside an
   Application, or both?
2. **Boundaries:** do traits and policies apply to a composite component as
   a whole, to its parts, or both? How are values passed to the parts, and
   how are their status and outputs exposed?
3. **Versions:** how do composition and versioning interact: does a
   composite pin the versions of its parts?

## API

The API group is `katamaran.io`
([ADR-0004](../decisions/0004-api-group.md)).

1. **Versions:** the API starts at `v1alpha1`. Is a conversion path to
   later versions planned, and from which version on?
2. **Groups:** do all resources stay in `katamaran.io`, or are some split
   into more specific groups later?

## Implementation

The operator is built on `controller-runtime`, without the Kubebuilder scaffold,
with a layout of its own ([ADR-0005](../decisions/0005-controller-runtime.md)).
Resources are written with server-side apply
([ADR-0007](../decisions/0007-write-resources-with-server-side-apply.md)),
Applications are validated by the CRD schema until definitions exist
([ADR-0008](../decisions/0008-validate-with-the-crd-schema.md)), and the image
is built with `ko` ([ADR-0009](../decisions/0009-images-with-ko-and-podman.md)).

## Command line

The manager parses its few flags with the standard library's `flag`
package.

1. **Parsing:** when parsing gets more complex, as in a `katamaran` CLI,
   [Kong](https://github.com/alecthomas/kong) is the library to consider.
2. **Terminal output:** a CLI would use the charm.sh libraries, like the
   manager's logs, which are to use Charm's `log` (step 1.3 of spec
   `0001`).

## Testing

1. **Assertions and waits:** tests with only the standard library are
   verbose, and envtest tests and acceptance steps mostly wait for the
   cluster to reach a state. Gomega without Ginkgo is the library to
   consider, for its matchers and its `Eventually` and `Consistently`, with
   go-cmp for struct diffs and our own helpers on top, in the glossary's
   terms. testify or a thin layer of our own are the alternatives. To decide
   at the start of step 1.4 of spec `0001`.
2. **Ginkgo, considered and left out:** it would be a second BDD layer next
   to the Gherkin fixtures run by Godog, replaces the structure of `go test`
   with nested closures, and needs its own CLI for its best features. Plain
   `go test` covers the rest with `TestMain`, `t.Cleanup`, subtests and
   `-run`. To reconsider only if envtest suites grow into many ordered
   scenarios with shared setup.

## Delivery

1. **Distribution:** the deployment manifests are plain YAML
   ([ADR-0005](../decisions/0005-controller-runtime.md)), and `ko resolve`
   turns them into one install file per release
   ([ADR-0009](../decisions/0009-images-with-ko-and-podman.md)), released
   with GoReleaser ([ADR-0010](../decisions/0010-release-with-goreleaser.md)).
   Is a Helm chart wanted on top for people who install that way?
2. **Tracker:** where are the steps of a spec synced to, if anywhere
   ([ADR-0002](../decisions/0002-spec-driven-development-workflow.md))?
