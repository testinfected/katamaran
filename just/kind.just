# The Kind clusters of the acceptance tests, shared by the justfile and its
# cluster module

# The cluster the recipes work on, unless given with --cluster
kind_cluster := env("KIND_CLUSTER_NAME", "katamaran")

# The Kind node images of the supported Kubernetes versions, the three latest
# minor releases (ADR-0006): the newest follows k8s.io/api in go.mod, and each
# is the one Kind's release lists for its version
newest_node_image := "kindest/node:v1.37.0@sha256:a1ed56cfb0e7b93589bdf97c8cd566405a265939e3620fc4f5de89adff580ae5"
oldest_node_image := "kindest/node:v1.35.8@sha256:07b2536e30b803ed61d1677a79df6115f798ce64c80f9e22f6ed45afd09323c0"

# A cluster's kubeconfig, kept apart from ~/.kube/config
kubeconfig_suffix := "-kind.kubeconfig"
kubeconfig(cluster) := justfile_directory() / cluster + kubeconfig_suffix
