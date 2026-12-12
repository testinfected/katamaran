# Decisions

* [ADR convention (Nygard style for OKF)](adr-convention.md) - How architecture decisions are recorded in this bundle: one Decision concept per ADR with Nygard's Context, Decision and Consequences sections, and the ADR status kept only in OKF frontmatter.
* [ADR-0001: Record architecture decisions](0001-record-architecture-decisions.md) - We record architecturally significant decisions as Nygard-style ADRs stored as OKF Decision concepts in the knowledge bundle.
* [ADR-0002: Spec-driven development workflow](0002-spec-driven-development-workflow.md) - Work is specified per feature under specs/NNNN-slug/ with spec.md (stories), plan.md (design), human-readable example fixtures and tasks.md, kept up to date as the feature evolves, each phase and step one commit reviewed by a person.
* [ADR-0003: Clean-slate OAM runtime](0003-clean-slate-oam-runtime.md) - Katamaran is written from scratch as an OAM runtime for Kubernetes, not a fork of KubeVela and not 100% compatible with it: it keeps KubeVela's good parts with a much cleaner implementation and a modernized feature set, and makes the transition from KubeVela as easy as the differences allow.
* [ADR-0004: API group](0004-api-group.md) - Katamaran's custom resources use its own API group, katamaran.io, rather than KubeVela's core.oam.dev.
* [ADR-0005: Build on controller-runtime](0005-controller-runtime.md) - Katamaran is a Go operator built on controller-runtime used directly, with controller-gen and envtest as tools, a layout of our own and plain YAML deployment manifests, without the Kubebuilder scaffold.
