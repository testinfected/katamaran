---
type: Decision
title: "ADR-0009: Images with ko, containers with Podman"
description: "The manager image is built with ko, which resolves ko:// image references in the plain YAML manifests to digests, and containers, Kind's nodes included, run with Podman rather than Docker."
tags: [adr, build, containers]
generated: { by: agent/claude, at: "2026-12-13T04:12:15Z" }
status: draft
---

## Context

Katamaran's manager runs as a Deployment, from a container image built from
the Go module ([ADR-0005](0005-controller-runtime.md)). The image is built
for the acceptance tests on Kind
([ADR-0006](0006-test-levels-and-acceptance-harness.md)) and for releases.
The deployment manifests are plain YAML, so the image reference in them
needs another means than overlays or values to change between builds.

The ways to build the image:

- **A multi-stage Dockerfile**: the usual way, needing Docker or BuildKit,
  a Dockerfile and `.dockerignore` to maintain, `buildx` for several
  architectures, and a tag substituted in the manifests by a script.
- **`ko`**, a CNCF project used by Knative, Tekton and Sigstore: it runs
  `go build` and puts the binary on a minimal base image, with no Dockerfile
  and no daemon. Builds are reproducible, run as non-root, and come with an
  SBOM; several architectures need one flag. `ko resolve` builds the images
  referenced as `ko://<import path>` in YAML and prints the manifests with
  each reference replaced by the image's digest; `ko apply` also applies
  them. With `KO_DOCKER_REPO=kind.local`, images are loaded into Kind. It
  only builds Go, with CGO off by default.

Kind runs its nodes as containers, with Docker or, as an experimental
provider, Podman. We prefer Podman, which runs rootless and without a
daemon. Kind's rootless mode needs cgroup v2 with the `cpu`, `cpuset`,
`io`, `memory` and `pids` controllers delegated to the user, and Kind's
documentation asks for some iptables kernel modules to be loaded.

## Decision

We will build the manager image with **`ko`**, and run containers with
**Podman** rather than Docker.

- The manifests in `config/` reference the manager image as
  `ko://github.com/testinfected/katamaran/cmd/katamaran`. `ko resolve`
  produces the install file of a release; `ko apply` deploys to a cluster.
- For the acceptance tests, `KO_DOCKER_REPO=kind.local` loads the image
  into the Kind cluster.
- Kind runs on Podman, with `KIND_EXPERIMENTAL_PROVIDER=podman` set by
  mise for the project.
- The acceptance cluster is IPv4 only: its nodes run on a Podman network of
  our own without IPv6, named by `KIND_EXPERIMENTAL_PODMAN_NETWORK`, rather
  than on the dual-stack network Kind creates by default. The Kind
  configuration sets `networking.ipFamily: ipv4` and
  `kubeProxyMode: nftables`.
- `ko` is installed by mise. Podman is installed with the system.

## Consequences

- There is no Dockerfile to maintain, and image references in the plain
  YAML manifests are resolved to digests, which answers how the image
  changes between builds without overlays.
- Images are small, have no shell and run as non-root.
- Nothing but Go can be added to the image without a base image of our own.
  Katamaran is pure Go, CUE's evaluator included.
- Contributors learn `ko://` references and `KO_DOCKER_REPO`.
- Kind's Podman provider is experimental: a Kind or Podman upgrade may break
  the acceptance cluster. If `kind.local` doesn't load images through
  Podman, `ko build --tarball` followed by `kind load image-archive` does
  the same. Both are checked when the first cluster is created.
- Rootless Podman needs the cgroup delegation above on each machine that
  runs the acceptance tests, CI included. An IPv4-only network and
  kube-proxy in nftables mode should avoid the IPv6 and legacy iptables
  kernel modules Kind's rootless documentation asks for; the first cluster
  shows whether `iptable_nat` is still needed, and whether the network
  variable is the one the Podman provider reads.
- IPv6 and dual-stack behaviour isn't tested.
