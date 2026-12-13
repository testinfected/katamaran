# The Kind clusters of the acceptance tests, shared by the justfile and its
# cluster module

# The cluster the recipes work on, unless given with --cluster
kind_cluster := env("KIND_CLUSTER_NAME", "katamaran")

# A cluster's kubeconfig, kept apart from ~/.kube/config
kubeconfig_suffix := "-kind.kubeconfig"
kubeconfig(cluster) := justfile_directory() / cluster + kubeconfig_suffix
