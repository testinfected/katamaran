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

# Lint the knowledge bundle and the Go code
lint:
    okf validate knowledge --strict
    rumdl check knowledge
    golangci-lint run

# Build the manager binary into bin/
build: bin-dir
    go build -o {{ bin_dir }}/katamaran ./cmd/katamaran

# Run the tests, one sentence per test
test *args:
    gotestsum --format testdox -- {{ args }} ./...

# Run the manager locally against the Kind cluster, with text logs
run *args:
    KUBECONFIG={{ kubeconfig }} go run ./cmd/katamaran --log-format=text {{ args }}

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

# Build the manager image with ko, load it into the Kind cluster and deploy it
deploy:
    export KUBECONFIG={{ kubeconfig }}
    # ko's kind.local and kind load docker-image look for Docker: build into Podman, then load an archive (ADR-0009)
    manifests=$(DOCKER_HOST=unix://${XDG_RUNTIME_DIR}/podman/podman.sock KO_DOCKER_REPO=ko.local ko resolve -f config/manager)
    archive=$(mktemp --suffix=.tar)
    trap 'rm -f "${archive}"' EXIT
    for image in $(echo "${manifests}" | sed -n 's/^ *image: \(ko\.local\/.*\)$/\1/p' | sort -u); do
        podman save --quiet --format docker-archive -o "${archive}" "${image}"
        kind load image-archive "${archive}"
    done
    echo "${manifests}" | kubectl apply -f -
    kubectl -n katamaran-system rollout status deployment/katamaran-manager --timeout=120s
