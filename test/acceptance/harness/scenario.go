//go:build acceptance

// Package harness holds what the steps of the acceptance tests share: the
// cluster, the state of a scenario, the checks and the tables.
package harness

// Scenario is the state of one scenario, which the groups of steps share.
type Scenario struct {
	// Cluster is the cluster the scenario runs on. Its clients are
	// promoted, so steps call s.Client.
	*Cluster
	// Namespace is the namespace of the scenario, created before it.
	Namespace string
}
