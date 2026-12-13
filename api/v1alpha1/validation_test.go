package v1alpha1_test

import (
	"fmt"
	"os"
	"testing"

	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/testinfected/katamaran/internal/testenv"
)

// k8s is a client of the envtest API server, which has the generated CRD.
var k8s client.Client

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	cfg, stop, err := testenv.Start()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer stop()
	if k8s, err = client.New(cfg, client.Options{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

// application returns an Application named name with the components, given
// as YAML, as a client sends it.
func application(t *testing.T, name, components string) *unstructured.Unstructured {
	t.Helper()
	doc := fmt.Sprintf(`
apiVersion: katamaran.io/v1alpha1
kind: Application
metadata:
  name: %s
  namespace: default
spec:
  components: %s
`, name, components)
	var app unstructured.Unstructured
	NewWithT(t).Expect(yaml.Unmarshal([]byte(doc), &app.Object)).To(Succeed())
	return &app
}

// create creates an Application with strict field validation, as kubectl
// does.
func create(t *testing.T, app *unstructured.Unstructured) error {
	return k8s.Create(t.Context(), app, client.FieldValidation("Strict"))
}

func TestValidApplicationIsAccepted(t *testing.T) {
	g := NewWithT(t)

	app := application(t, "valid", `[{name: web, type: stateless, properties: {image: nginx:1.27, replicas: 2, ports: [{port: 80, name: http}, {port: 443, name: https}], env: [{name: A, value: b}]}}]`)

	g.Expect(create(t, app)).To(Succeed())
}

func TestInvalidApplicationsAreRejected(t *testing.T) {
	cases := []struct {
		mistake    string
		name       string
		components string
		message    string
	}{
		{"unknown type", "unknown-type", `[{name: web, type: webserver, properties: {image: nginx:1.27}}]`, "spec.components[0].type: Unsupported value"},
		{"missing image", "missing-image", `[{name: web, type: stateless, properties: {replicas: 2}}]`, "spec.components[0].properties.image: Required value"},
		{"empty image", "empty-image", `[{name: web, type: stateless, properties: {image: ""}}]`, "spec.components[0].properties.image in body should be at least 1 chars long"},
		{"negative replicas", "negative-replicas", `[{name: web, type: stateless, properties: {image: nginx:1.27, replicas: -1}}]`, "spec.components[0].properties.replicas in body should be greater than or equal to 0"},
		{"port out of range", "port-out-of-range", `[{name: web, type: stateless, properties: {image: nginx:1.27, ports: [{port: 0}]}}]`, "spec.components[0].properties.ports[0].port in body should be greater than or equal to 1"},
		{"port above 65535", "port-above-range", `[{name: web, type: stateless, properties: {image: nginx:1.27, ports: [{port: 65536}]}}]`, "spec.components[0].properties.ports[0].port in body should be less than or equal to 65535"},
		{"unknown property", "unknown-property", `[{name: web, type: stateless, properties: {image: nginx:1.27, replica: 2}}]`, `unknown field "spec.components[0].properties.replica"`},
		{"invalid name", "invalid-name", `[{name: Web, type: stateless, properties: {image: nginx:1.27}}]`, "spec.components[0].name in body should match"},
		{"unnamed ports", "unnamed-ports", `[{name: web, type: stateless, properties: {image: nginx:1.27, ports: [{port: 80}, {port: 443}]}}]`, "spec.components[0].properties.ports: Invalid value: ports must all be named when there are several"},
		{"invalid port name", "invalid-port-name", `[{name: web, type: stateless, properties: {image: nginx:1.27, ports: [{port: 80, name: HTTP}]}}]`, "spec.components[0].properties.ports[0].name in body should match"},
		{"no components", "no-components", `[]`, "spec.components in body should have at least 1 items"},
		{"duplicate component names", "duplicate-names", `[{name: web, type: stateless, properties: {image: nginx:1.27}}, {name: web, type: stateless, properties: {image: nginx:1.28}}]`, `spec.components[1]: Duplicate value: {"name":"web"}`},
		{"name longer than a label value", "a-name-that-is-much-longer-than-sixty-three-characters-the-label-limit", `[{name: web, type: stateless, properties: {image: nginx:1.27}}]`, "the name of an Application must be at most 63 characters"},
	}
	for _, c := range cases {
		t.Run(c.mistake, func(t *testing.T) {
			g := NewWithT(t)

			err := create(t, application(t, c.name, c.components))

			g.Expect(err).To(MatchError(ContainSubstring(c.message)))
		})
	}
}
