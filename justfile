#!/usr/bin/env just --justfile
set default-script
set lazy
set unstable

# Location to install dependencies to
bin_dir := justfile_directory() / "bin"

mod_version(mod) := shell("go list -m -f '{{if .Replace}}{{.Replace.Version}}{{else}}{{.Version}}{{end}}' $1", mod)
kube_api := "k8s.io/api"
kube_version(api_version) := replace_regex(api_version, "^v?[0-9]+\\.([0-9]+).*", "1.$1")
envtest := "sigs.k8s.io/controller-runtime/tools/setup-envtest"
envtest_version := mod_version("sigs.k8s.io/controller-runtime")
use_envtest(print) := shell(f'{{ bin_dir }}/setup-envtest use {{ kube_version(mod_version(kube_api)) }} --bin-dir {{ bin_dir }} -p {{ print }}')

# The acceptance cluster's kubeconfig, kept apart from ~/.kube/config
kubeconfig := justfile_directory() / "katamaran-kind.kubeconfig"

_:
    just --list

# Lint the knowledge bundle
lint:
    okf validate knowledge --strict
    rumdl check knowledge

# Install a tool binary
install tool version: bin-dir
    cd {{ bin_dir }}
    bin=`basename {{ tool }}`
    target=${bin}-{{ version }}
    [ -f "${target}" ] && [ "$(readlink -- "${bin}" 2>/dev/null)" = "${target}" ] || {
        package={{ tool }}@{{ version }}
        echo "Downloading ${package}"
        target=${bin}-{{ version }}
        rm -f "${target}"
        GOBIN={{ bin_dir }} go install ${package}
        mv ${bin} ${target}
        ln -sf ${target} ${bin}
    }

bin-dir:
    mkdir -p {{ bin_dir }}

# Install setup-envtest and the API server and etcd binaries for envtest
envtest: (install envtest envtest_version)
    echo '{{ style("command", "Setting up envtest binaries...") }}'
    echo '{{ use_envtest("overview") }}'

# Create the Kind cluster for the acceptance tests, on an IPv4-only Podman network
cluster:
    podman network exists ${KIND_EXPERIMENTAL_PODMAN_NETWORK} || podman network create ${KIND_EXPERIMENTAL_PODMAN_NETWORK}
    kind get clusters | grep -qx ${KIND_CLUSTER_NAME} || systemd-run --user --scope --quiet -p Delegate=yes kind create cluster --config test/acceptance/kind.yaml --kubeconfig {{ kubeconfig }}

# Delete the Kind cluster and its network
cluster-delete:
    kind delete cluster --kubeconfig {{ kubeconfig }}
    ! podman network exists ${KIND_EXPERIMENTAL_PODMAN_NETWORK} || podman network rm ${KIND_EXPERIMENTAL_PODMAN_NETWORK}
