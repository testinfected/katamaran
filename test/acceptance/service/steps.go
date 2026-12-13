//go:build acceptance

// Package service holds the acceptance steps on the Services Katamaran
// creates.
package service

import (
	"context"
	"strconv"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/katamaran/test/acceptance/harness"
)

// services are the columns of a table of Services.
var services = harness.Columns[core.Service]{
	"name": func(s core.Service) string { return s.Name },
	"type": func(s core.Service) string { return string(s.Spec.Type) },
}

// ports are the columns of a table of the ports of a Service.
var ports = harness.Columns[core.ServicePort]{
	"name":        func(p core.ServicePort) string { return p.Name },
	"port":        func(p core.ServicePort) string { return strconv.Itoa(int(p.Port)) },
	"target port": func(p core.ServicePort) string { return p.TargetPort.String() },
	"protocol":    func(p core.ServicePort) string { return string(p.Protocol) },
}

// Steps are the steps on Services.
type Steps struct {
	*harness.Scenario
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	sc.Step(`^the Services are:$`, s.expectServices)
	sc.Step(`^the Service "([^"]*)" exposes the ports:$`, s.expectPorts)
	sc.Step(`^there are no Services$`, s.expectNoServices)
}

// expectServices checks that the Services of the scenario's namespace are
// those of the table, on the columns it has.
func (s Steps) expectServices(ctx context.Context, table *godog.Table) error {
	examples, err := harness.NewExamples("Services", table, services)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		g.Expect(examples.Of(s.list(ctx, g))).To(ConsistOf(examples.Expected()))
	})
}

// expectPorts checks that a Service exposes exactly the ports of the table.
func (s Steps) expectPorts(ctx context.Context, name string, table *godog.Table) error {
	examples, err := harness.NewExamples("ports", table, ports)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		var service core.Service
		g.Expect(s.Cluster.Client.Get(ctx, client.ObjectKey{Namespace: s.Namespace, Name: name}, &service)).To(Succeed())
		g.Expect(examples.Of(service.Spec.Ports)).To(ConsistOf(examples.Expected()))
	})
}

// expectNoServices checks that the scenario's namespace has no Service. It
// follows a step that waited for the component's Deployment, which is
// applied before its Service, so it doesn't wait.
func (s Steps) expectNoServices(ctx context.Context) error {
	return harness.Check(func(g Gomega) {
		g.Expect(s.list(ctx, g)).To(BeEmpty())
	})
}

func (s Steps) list(ctx context.Context, g Gomega) []core.Service {
	var list core.ServiceList
	g.Expect(s.Cluster.Client.List(ctx, &list, client.InNamespace(s.Namespace))).To(Succeed())
	return list.Items
}
