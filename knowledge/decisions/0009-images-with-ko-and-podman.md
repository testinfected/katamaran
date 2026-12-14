---
type: Decision
title: "ADR-0009: Images with ko, containers with Podman"
description: "The manager image is built with ko, which resolves ko:// image references in the plain YAML manifests to digests, and containers, Kind's nodes included, run with Podman rather than Docker."
tags: [adr, build, containers]
generated: { by: agent/claude, at: "2026-12-14T04:13:33Z" }
status: stable
decided: 2026-12-14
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
- For the acceptance tests, `ko resolve` builds the image into Podman
  (`KO_DOCKER_REPO=ko.local`, with `DOCKER_HOST` on Podman's socket); the
  image is saved with `podman save` and loaded with
  `kind load image-archive`, then the resolved manifests are applied. `ko`'s
  `kind.local` and `kind load docker-image` aren't used: they look for
  Docker, and pick it whenever its daemon runs, even with the Podman
  provider set.
- Kind runs on Podman, with `KIND_EXPERIMENTAL_PROVIDER=podman` set by
  mise for the project.
- The acceptance cluster is IPv4 only: its nodes run on a Podman network of
  our own without IPv6, named by `KIND_EXPERIMENTAL_PODMAN_NETWORK`, rather
  than on the dual-stack network Kind creates by default. The Kind
  configuration sets `networking.ipFamily: ipv4` and
  `kubeProxyMode: nftables`.
- `kind create cluster` runs in a systemd scope of its own with
  `Delegate=yes` (`systemd-run --user --scope`), so it gets every cgroup
  controller it needs whatever slice it is started from.
- The cluster's kubeconfig is a file of the project, not `~/.kube/config`,
  so creating the cluster never changes the user's current context. It is
  named after the cluster, `<cluster>-kind.kubeconfig`.
- The `cluster` module of the justfile creates, deletes and lists the
  clusters: `just cluster create`, `delete` and `list`. Its recipes, and
  those that deploy or test, work on the cluster given with
  `--cluster <name>`, `katamaran` by default. Clusters share the Podman
  network, which is deleted with the last of them.
- The images the acceptance tests run, such as `nginx` for a component that
  must answer and `curlimages/curl` to call it, are pinned by digest in the
  justfile and loaded into Kind by `just test-images`, the same way as the
  manager image. The node never pulls them, so a fresh cluster neither
  waits on the network nor meets Docker Hub's pull limits.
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
  the acceptance cluster.
- Loading the image takes three tools instead of `ko apply` alone, inside
  the `deploy` recipe, and needs Podman's socket (`podman.socket`) to be
  active.
- Rootless Podman needs the user's systemd service to delegate the `cpu`,
  `cpuset`, `io`, `memory` and `pids` controllers, on each machine that runs
  the acceptance tests. A desktop session may start programs in a slice
  that passes only `memory` and `pids` down, which Kind refuses; the
  systemd scope works around it, but needs a user systemd instance, which a
  CI runner may not have.
- The Podman provider reads `KIND_EXPERIMENTAL_PODMAN_NETWORK`, and Kind
  warns that overriding the network is unsupported: an upgrade may change
  it.
- No kernel module has to be loaded by hand: `iptable_nat` is loaded on
  demand when the cluster starts, and nothing needs the IPv6 ones.
- IPv6 and dual-stack behaviour isn't tested.
