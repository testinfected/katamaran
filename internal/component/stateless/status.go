package stateless

import (
	"fmt"

	apps "k8s.io/api/apps/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// Status reports whether component c is ready, from its Deployment as the
// API server stored it, and if not, says why in its message. The component
// is ready when the Deployment runs what was last applied: every desired
// replica is updated and available, zero included.
func Status(c v1alpha1.Component, deployment *apps.Deployment) v1alpha1.ComponentStatus {
	status := v1alpha1.ComponentStatus{
		Name:    c.Name,
		Ready:   rolledOut(deployment) && allAvailable(deployment),
		Details: details(c, deployment),
	}
	if !status.Ready {
		status.Message = replicasReady(deployment)
	}
	return status
}

// details are the facts about component c for people to read: its replicas,
// and the address of its Service when it is exposed.
func details(c v1alpha1.Component, deployment *apps.Deployment) map[string]string {
	details := map[string]string{"replicas": replicas(deployment)}
	if Exposed(c) {
		details["address"] = address(c, deployment.Namespace)
	}
	return details
}

// replicas shows the replicas of the Deployment as available over desired.
func replicas(d *apps.Deployment) string {
	return fmt.Sprintf("%d/%d", d.Status.AvailableReplicas, desiredReplicas(d))
}

// address returns the name the Service of component c answers to inside
// the cluster, in namespace.
func address(c v1alpha1.Component, namespace string) string {
	return fmt.Sprintf("%s.%s.svc.cluster.local", c.Name, namespace)
}

// replicasReady says how many of the desired replicas of the Deployment are
// available.
func replicasReady(d *apps.Deployment) string {
	return fmt.Sprintf("%d of %d replicas ready", d.Status.AvailableReplicas, desiredReplicas(d))
}

// rolledOut tells whether every pod of the Deployment runs its latest
// template, available or not: the Deployment controller has seen the
// latest generation, and has no pod left of an older one.
func rolledOut(d *apps.Deployment) bool {
	desired := desiredReplicas(d)
	return d.Status.ObservedGeneration >= d.Generation &&
		d.Status.UpdatedReplicas == desired &&
		d.Status.Replicas == desired
}

// allAvailable tells whether every desired replica of the Deployment is
// available.
func allAvailable(d *apps.Deployment) bool {
	return d.Status.AvailableReplicas == desiredReplicas(d)
}

// desiredReplicas returns the replicas the Deployment asks for, one when
// left out, as Kubernetes defaults it.
func desiredReplicas(d *apps.Deployment) int32 {
	if d.Spec.Replicas == nil {
		return 1
	}
	return *d.Spec.Replicas
}
