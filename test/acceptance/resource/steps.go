//go:build acceptance

// Package resource holds the acceptance steps on the resources Katamaran
// creates, of every kind: which there are, their owner, labels and
// selectors.
package resource

import (
	"context"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/katamaran/test/acceptance/harness"
)

// resource is a resource of the scenario's namespace, with its kind.
type resource struct {
	kind   string
	object meta.Object
}

// resources are the columns of a table of resources.
var resources = harness.Columns[resource]{
	"kind":  func(r resource) string { return r.kind },
	"name":  func(r resource) string { return r.object.GetName() },
	"owner": func(r resource) string { return harness.Owner(r.object) },
}

// Steps are the steps on resources of every kind.
type Steps struct {
	*harness.Scenario
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	sc.Step(`^the resources are:$`, s.expectResources)
	sc.Step(`^the Deployment "([^"]*)", its pods and the Service "([^"]*)" have the labels:$`, s.expectLabels)
	sc.Step(`^the Deployment "([^"]*)" and the Service "([^"]*)" select the pods with only the labels:$`, s.expectSelectors)
}

// expectResources checks that the Deployments and Services of the
// scenario's namespace are those of the table, on the columns it has.
func (s Steps) expectResources(ctx context.Context, table *godog.Table) error {
	examples, err := harness.NewExamples("resources", table, resources)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		var deployments apps.DeploymentList
		g.Expect(s.Cluster.Client.List(ctx, &deployments, client.InNamespace(s.Namespace))).To(Succeed())
		var services core.ServiceList
		g.Expect(s.Cluster.Client.List(ctx, &services, client.InNamespace(s.Namespace))).To(Succeed())
		var found []resource
		for i := range deployments.Items {
			found = append(found, resource{"Deployment", &deployments.Items[i]})
		}
		for i := range services.Items {
			found = append(found, resource{"Service", &services.Items[i]})
		}
		g.Expect(examples.Of(found)).To(ConsistOf(examples.Expected()))
	})
}

// expectLabels checks that a Deployment, the pods it creates and a Service
// have the labels of the table, among others.
func (s Steps) expectLabels(ctx context.Context, deployment, service string, table *godog.Table) error {
	labels, err := labelsOf(table)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		d, svc := s.get(ctx, g, deployment, service)
		for label, value := range labels {
			g.Expect(d.Labels).To(HaveKeyWithValue(label, value), "Deployment %s", d.Name)
			g.Expect(d.Spec.Template.Labels).To(HaveKeyWithValue(label, value), "pods of the Deployment %s", d.Name)
			g.Expect(svc.Labels).To(HaveKeyWithValue(label, value), "Service %s", svc.Name)
		}
	})
}

// expectSelectors checks that a Deployment and a Service select their pods
// with exactly the labels of the table.
func (s Steps) expectSelectors(ctx context.Context, deployment, service string, table *godog.Table) error {
	labels, err := labelsOf(table)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		d, svc := s.get(ctx, g, deployment, service)
		g.Expect(d.Spec.Selector.MatchLabels).To(Equal(labels), "selector of the Deployment %s", d.Name)
		g.Expect(d.Spec.Selector.MatchExpressions).To(BeEmpty(), "selector of the Deployment %s", d.Name)
		g.Expect(svc.Spec.Selector).To(Equal(labels), "selector of the Service %s", svc.Name)
	})
}

func (s Steps) get(ctx context.Context, g Gomega, deployment, service string) (apps.Deployment, core.Service) {
	var d apps.Deployment
	g.Expect(s.Cluster.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: deployment}, &d)).To(Succeed())
	var svc core.Service
	g.Expect(s.Cluster.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: service}, &svc)).To(Succeed())
	return d, svc
}

// labelsOf reads a table of labels, with a label and a value per row.
func labelsOf(table *godog.Table) (map[string]string, error) {
	t, err := harness.ReadTable(table)
	if err != nil {
		return nil, err
	}
	if err := t.OnlyColumns(func(c string) bool { return c == "label" || c == "value" }); err != nil {
		return nil, err
	}
	labels := map[string]string{}
	for _, row := range t.Rows {
		labels[row["label"]] = row["value"]
	}
	return labels, nil
}
