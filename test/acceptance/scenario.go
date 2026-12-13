//go:build acceptance

package acceptance

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/cucumber/godog"
	core "k8s.io/api/core/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/yaml"

	"github.com/testinfected/katamaran/test/acceptance/application"
	"github.com/testinfected/katamaran/test/acceptance/deployment"
	"github.com/testinfected/katamaran/test/acceptance/harness"
	"github.com/testinfected/katamaran/test/acceptance/pod"
	"github.com/testinfected/katamaran/test/acceptance/resource"
	"github.com/testinfected/katamaran/test/acceptance/service"
)

// managerNamespace is where Katamaran's manager runs.
const managerNamespace = "katamaran-system"

// scenario runs one scenario: it creates its namespace, registers the steps
// of each domain concept, and cleans up after it.
type scenario struct {
	*harness.Scenario
}

func newScenario(c *harness.Cluster) scenario {
	return scenario{&harness.Scenario{Cluster: c}}
}

func (s scenario) register(sc *godog.ScenarioContext) {
	sc.Before(s.createNamespace)
	sc.After(s.cleanUp)

	application.Steps{Scenario: s.Scenario}.Register(sc)
	deployment.Steps{Scenario: s.Scenario}.Register(sc)
	service.Steps{Scenario: s.Scenario}.Register(sc)
	resource.Steps{Scenario: s.Scenario}.Register(sc)
	pod.Steps{Scenario: s.Scenario}.Register(sc)
}

// createNamespace gives the scenario a namespace of its own.
func (s scenario) createNamespace(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
	s.Namespace = "kat-" + rand.String(6)
	ns := &core.Namespace{Name: s.Namespace}
	return ctx, s.Cluster.Client.Create(ctx, ns)
}

// cleanUp deletes the scenario's namespace. When the scenario failed, it
// first prints what the namespace holds, and keeps the namespace if
// KEEP_NAMESPACE is set.
func (s scenario) cleanUp(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
	if err != nil {
		fmt.Print(s.dump(ctx, sc.Name))
		if os.Getenv("KEEP_NAMESPACE") != "" {
			fmt.Printf("Kept namespace %s of scenario %q\n", s.Namespace, sc.Name)
			return ctx, nil
		}
	}
	ns := &core.Namespace{Name: s.Namespace}
	return ctx, s.Cluster.Client.Delete(ctx, ns)
}

// dump returns the Applications, events and Deployments of the scenario's
// namespace, and the manager's latest logs.
func (s scenario) dump(ctx context.Context, name string) string {
	var w strings.Builder
	fmt.Fprintf(&w, "\n=== Scenario %q failed, in namespace %s\n", name, s.Namespace)

	found, err := s.Cluster.Dynamic.Resource(application.Resource).Namespace(s.Namespace).List(ctx, meta.ListOptions{})
	if err == nil {
		for _, app := range found.Items {
			unstructured.RemoveNestedField(app.Object, "metadata", "managedFields")
		}
	}
	section(&w, "Applications", found, err)

	events, err := s.Cluster.Clientset.CoreV1().Events(s.Namespace).List(ctx, meta.ListOptions{})
	fmt.Fprintln(&w, "--- Events")
	if err != nil {
		fmt.Fprintln(&w, err)
	} else {
		for _, e := range events.Items {
			fmt.Fprintf(&w, "%s %s %s/%s: %s\n", e.Type, e.Reason, e.InvolvedObject.Kind, e.InvolvedObject.Name, e.Message)
		}
	}

	deployments, err := s.Cluster.Clientset.AppsV1().Deployments(s.Namespace).List(ctx, meta.ListOptions{})
	if err == nil {
		for i := range deployments.Items {
			deployments.Items[i].ManagedFields = nil
		}
	}
	section(&w, "Deployments", deployments, err)

	fmt.Fprintln(&w, "--- Manager logs")
	pods, err := s.Cluster.Clientset.CoreV1().Pods(managerNamespace).List(ctx, meta.ListOptions{LabelSelector: "app.kubernetes.io/component=manager"})
	if err != nil {
		fmt.Fprintln(&w, err)
		return w.String()
	}
	for _, pod := range pods.Items {
		logs, err := s.Cluster.Clientset.CoreV1().Pods(managerNamespace).
			GetLogs(pod.Name, &core.PodLogOptions{TailLines: new(int64(50))}).DoRaw(ctx)
		if err != nil {
			fmt.Fprintln(&w, err)
			continue
		}
		fmt.Fprintf(&w, "%s:\n%s\n", pod.Name, logs)
	}
	return w.String()
}

func section(w *strings.Builder, title string, obj any, err error) {
	fmt.Fprintf(w, "--- %s\n", title)
	if err != nil {
		fmt.Fprintln(w, err)
		return
	}
	out, err := yaml.Marshal(obj)
	if err != nil {
		fmt.Fprintln(w, err)
		return
	}
	fmt.Fprintln(w, string(out))
}
