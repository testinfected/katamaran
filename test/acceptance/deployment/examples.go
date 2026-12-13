//go:build acceptance

package deployment

import (
	"strconv"

	"github.com/cucumber/godog"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	"github.com/testinfected/katamaran/test/acceptance/harness"
)

// deployments are the columns of a table of Deployments.
var deployments = harness.Columns[apps.Deployment]{
	"name":     func(d apps.Deployment) string { return d.Name },
	"image":    func(d apps.Deployment) string { return container(d).Image },
	"replicas": replicas,
	"owner":    func(d apps.Deployment) string { return harness.Owner(&d) },
}

// ports are the columns of a table of the ports of a container.
var ports = harness.Columns[core.ContainerPort]{
	"name":           func(p core.ContainerPort) string { return p.Name },
	"container port": func(p core.ContainerPort) string { return strconv.Itoa(int(p.ContainerPort)) },
	"protocol":       func(p core.ContainerPort) string { return string(p.Protocol) },
}

func newDeploymentExamples(table *godog.Table) (harness.Examples[apps.Deployment], error) {
	return harness.NewExamples("Deployments", table, deployments)
}

func newPortExamples(table *godog.Table) (harness.Examples[core.ContainerPort], error) {
	return harness.NewExamples("ports", table, ports)
}

// container returns the container of a Deployment, which has one, or an
// empty one.
func container(d apps.Deployment) core.Container {
	if len(d.Spec.Template.Spec.Containers) == 0 {
		return core.Container{}
	}
	return d.Spec.Template.Spec.Containers[0]
}

func replicas(d apps.Deployment) string {
	if d.Spec.Replicas == nil {
		return ""
	}
	return strconv.Itoa(int(*d.Spec.Replicas))
}
