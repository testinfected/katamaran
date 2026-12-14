# The Kind clusters of the acceptance tests: just cluster <recipe>
set default-script
set unstable

import "kind.just"

_:
    just --justfile {{ justfile() }} --list cluster

# Create a Kind cluster, on the IPv4-only Podman network the clusters share, with the newest supported Kubernetes unless given another node image
[arg("cluster", long="cluster")]
[arg("image", long="image")]
create cluster=kind_cluster image=newest_node_image:
    podman network create --ignore ${KIND_EXPERIMENTAL_PODMAN_NETWORK} >/dev/null
    kind get clusters 2>/dev/null | grep -qx {{ cluster }} || systemd-run --user --scope --quiet -p Delegate=yes kind create cluster --name {{ cluster }} --image {{ image }} --config {{ justfile_directory() / "test/acceptance/kind.yaml" }} --kubeconfig {{ kubeconfig(cluster) }}

# Delete a Kind cluster and its kubeconfig, and the network once no cluster is left on it, even when another delete removes it first
[arg("cluster", long="cluster")]
delete cluster=kind_cluster:
    kind delete cluster --name {{ cluster }} --kubeconfig {{ kubeconfig(cluster) }}
    rm -f {{ kubeconfig(cluster) }}
    [ -n "$(kind get clusters 2>/dev/null)" ] || podman network rm ${KIND_EXPERIMENTAL_PODMAN_NETWORK} >/dev/null 2>&1 || ! podman network exists ${KIND_EXPERIMENTAL_PODMAN_NETWORK}

# Print the path of a cluster's kubeconfig, e.g. set -x KUBECONFIG (just cluster kubeconfig)
[arg("cluster", long="cluster")]
kubeconfig cluster=kind_cluster:
    echo {{ kubeconfig(cluster) }}

# List the Kind clusters, with their kubeconfig; * marks the default one
list:
    for name in $(kind get clusters 2>/dev/null); do
        mark=" "
        [ "${name}" != "{{ kind_cluster }}" ] || mark="*"
        kubeconfig="{{ justfile_directory() }}/${name}{{ kubeconfig_suffix }}"
        [ -f "${kubeconfig}" ] || kubeconfig="-"
        printf '%s %-20s %s\n' "${mark}" "${name}" "${kubeconfig}"
    done
