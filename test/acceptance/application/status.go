//go:build acceptance

package application

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// observed is what the application developer reads of an Application: its
// generation and its status, as plain YAML.
type observed struct {
	Metadata struct {
		Generation int64 `json:"generation"`
	} `json:"metadata"`
	Status struct {
		ObservedGeneration int64            `json:"observedGeneration"`
		Conditions         []meta.Condition `json:"conditions"`
		Components         []component      `json:"components"`
	} `json:"status"`
}

// component is what the application developer reads of the status of a
// component.
type component struct {
	Name    string            `json:"name"`
	Ready   bool              `json:"ready"`
	Details map[string]string `json:"details"`
}

// components are the columns of a table of components.
var components = harness.Projection[component]{
	"name":  func(c component) string { return c.Name },
	"ready": func(c component) string { return strconv.FormatBool(c.Ready) },
}

// registerStatus registers the steps on the status of Applications.
func (s Steps) registerStatus(sc *godog.ScenarioContext) {
	sc.Step(`^the Application "([^"]*)" is ready$`, s.expectReady)
	sc.Step(`^the components of the Application "([^"]*)" are:$`, s.expectComponents)
	sc.Step(`^the details of the component "([^"]*)" of the Application "([^"]*)" are:$`, s.expectDetails)
}

// expectReady waits until the Application is ready, as of its latest
// generation.
func (s Steps) expectReady(ctx context.Context, name string) error {
	return harness.Eventually(func(g Gomega) {
		app := s.latest(ctx, g, name)
		g.Expect(apimeta.FindStatusCondition(app.Status.Conditions, "Ready")).
			To(HaveValue(And(
				HaveField("Status", meta.ConditionTrue),
				HaveField("ObservedGeneration", app.Metadata.Generation),
			)), "Ready condition of the Application %s", name)
	})
}

// expectComponents waits until the components of the Application report
// what the table says, in its order. Only the columns of the table are
// compared.
func (s Steps) expectComponents(ctx context.Context, name string, table *godog.Table) error {
	expectations, err := harness.NewExpectations("components", table, components)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		app := s.latest(ctx, g, name)
		g.Expect(expectations.Of(app.Status.Components)).To(Equal(expectations.Expected()), "components of the Application %s", name)
	})
}

// expectDetails waits until the component of the Application reports the
// details of the table, and no others. The table has one detail per row,
// its name then its value, where <namespace> stands for the namespace of
// the scenario.
func (s Steps) expectDetails(ctx context.Context, name, app string, table *godog.Table) error {
	expected := map[string]string{}
	for _, r := range table.Rows {
		if len(r.Cells) != 2 {
			return fmt.Errorf("a row of details must have a name and a value, not %d cells", len(r.Cells))
		}
		expected[r.Cells[0].Value] = strings.ReplaceAll(r.Cells[1].Value, "<namespace>", s.Namespace)
	}
	return harness.Eventually(func(g Gomega) {
		components := s.latest(ctx, g, app).Status.Components
		i := slices.IndexFunc(components, func(c component) bool { return c.Name == name })
		g.Expect(i).NotTo(Equal(-1), "component %s of the Application %s", name, app)
		g.Expect(components[i].Details).To(Equal(expected), "details of the component %s of the Application %s", name, app)
	})
}

// latest reads the Application, and checks that its status describes its
// latest generation: the status of an earlier one may no longer hold.
func (s Steps) latest(ctx context.Context, g Gomega, name string) observed {
	u, err := s.Dynamic.Resource(Resource).Namespace(s.Namespace).Get(ctx, name, meta.GetOptions{})
	g.Expect(err).NotTo(HaveOccurred())
	var app observed
	g.Expect(runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, &app)).To(Succeed())
	g.Expect(app.Status.ObservedGeneration).To(Equal(app.Metadata.Generation), "generation the status of the Application %s describes", name)
	return app
}
