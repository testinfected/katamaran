package stateless_test

import (
	"testing"

	. "github.com/onsi/gomega"
	"k8s.io/utils/ptr"

	"github.com/testinfected/katamaran/api/v1alpha1"
	"github.com/testinfected/katamaran/internal/component/stateless"
)

func web(replicas *int32) v1alpha1.Component {
	return v1alpha1.Component{
		Name: "web",
		Type: v1alpha1.ComponentTypeStateless,
		Properties: v1alpha1.StatelessProperties{
			Image:    "nginx:1.27",
			Replicas: replicas,
		},
	}
}

func TestDeploymentIsNamedAfterTheComponent(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", web(nil))

	g.Expect(d.Name).To(HaveValue(Equal("web")))
	g.Expect(d.Namespace).To(HaveValue(Equal("demo")))
}

func TestDeploymentRunsTheImageWithItsReplicas(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", web(ptr.To[int32](2)))

	g.Expect(d.Spec.Replicas).To(HaveValue(BeEquivalentTo(2)))
	g.Expect(d.Spec.Template.Spec.Containers).To(HaveExactElements(
		HaveField("Image", HaveValue(Equal("nginx:1.27"))),
	))
	g.Expect(d.Spec.Template.Spec.Containers[0].Name).To(HaveValue(Equal("web")))
}

func TestDeploymentLeavesReplicasToKubernetesWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", web(nil))

	g.Expect(d.Spec.Replicas).To(BeNil())
}

func TestDeploymentAndItsPodsAreLabelled(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", web(nil))

	labels := map[string]string{
		"katamaran.io/application":     "shop",
		"katamaran.io/component":       "web",
		"app.kubernetes.io/managed-by": "katamaran",
		"app.kubernetes.io/part-of":    "shop",
	}
	g.Expect(d.Labels).To(Equal(labels))
	g.Expect(d.Spec.Template.Labels).To(Equal(labels))
}

func TestDeploymentSelectsPodsWithKatamaranLabelsOnly(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", web(nil))

	g.Expect(d.Spec.Selector.MatchLabels).To(Equal(map[string]string{
		"katamaran.io/application": "shop",
		"katamaran.io/component":   "web",
	}))
}

func TestContainerHasTheEnvironmentOfTheComponent(t *testing.T) {
	g := NewWithT(t)
	mailer := v1alpha1.Component{
		Name: "mailer",
		Type: v1alpha1.ComponentTypeStateless,
		Properties: v1alpha1.StatelessProperties{
			Image: "registry.example.com/mailer:1.4",
			Env: []v1alpha1.EnvVar{
				{Name: "SMTP_HOST", Value: "smtp.example.com"},
				{Name: "SMTP_PORT", Value: "587"},
			},
		},
	}

	d := stateless.Deployment("shop", "demo", mailer)

	g.Expect(d.Spec.Template.Spec.Containers[0].Env).To(HaveExactElements(
		And(HaveField("Name", HaveValue(Equal("SMTP_HOST"))), HaveField("Value", HaveValue(Equal("smtp.example.com")))),
		And(HaveField("Name", HaveValue(Equal("SMTP_PORT"))), HaveField("Value", HaveValue(Equal("587")))),
	))
}

func TestContainerHasNoEnvironmentWhenNotGiven(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", web(nil))

	g.Expect(d.Spec.Template.Spec.Containers[0].Env).To(BeEmpty())
}

// api returns a component that listens on ports.
func api(ports ...v1alpha1.Port) v1alpha1.Component {
	return v1alpha1.Component{
		Name:       "api",
		Type:       v1alpha1.ComponentTypeStateless,
		Properties: v1alpha1.StatelessProperties{Image: "registry.example.com/api:2.0", Ports: ports},
	}
}

func TestContainerListensOnThePortsOfTheComponent(t *testing.T) {
	g := NewWithT(t)

	d := stateless.Deployment("shop", "demo", api(v1alpha1.Port{Port: 8080, Name: "http"}, v1alpha1.Port{Port: 9090}))

	g.Expect(d.Spec.Template.Spec.Containers[0].Ports).To(HaveExactElements(
		And(HaveField("ContainerPort", HaveValue(BeEquivalentTo(8080))), HaveField("Name", HaveValue(Equal("http"))), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
		And(HaveField("ContainerPort", HaveValue(BeEquivalentTo(9090))), HaveField("Name", BeNil()), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
	))
}

func TestComponentWithoutPortsIsNotExposed(t *testing.T) {
	g := NewWithT(t)

	g.Expect(stateless.Exposed(web(nil))).To(BeFalse())
}

func TestComponentWithPortsIsExposed(t *testing.T) {
	g := NewWithT(t)

	g.Expect(stateless.Exposed(api(v1alpha1.Port{Port: 8080}))).To(BeTrue())
}

func TestServiceIsNamedAfterTheComponentAndClusterInternal(t *testing.T) {
	g := NewWithT(t)

	s := stateless.Service("shop", "demo", api(v1alpha1.Port{Port: 8080}))

	g.Expect(s.Name).To(HaveValue(Equal("api")))
	g.Expect(s.Namespace).To(HaveValue(Equal("demo")))
	g.Expect(s.Spec.Type).To(HaveValue(BeEquivalentTo("ClusterIP")))
}

func TestServiceExposesEachPortOnTheSameNumber(t *testing.T) {
	g := NewWithT(t)

	s := stateless.Service("shop", "demo", api(v1alpha1.Port{Port: 8080, Name: "http"}, v1alpha1.Port{Port: 9090, Name: "metrics"}))

	g.Expect(s.Spec.Ports).To(HaveExactElements(
		And(HaveField("Name", HaveValue(Equal("http"))), HaveField("Port", HaveValue(BeEquivalentTo(8080))), HaveField("TargetPort.IntVal", BeEquivalentTo(8080)), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
		And(HaveField("Name", HaveValue(Equal("metrics"))), HaveField("Port", HaveValue(BeEquivalentTo(9090))), HaveField("TargetPort.IntVal", BeEquivalentTo(9090)), HaveField("Protocol", HaveValue(BeEquivalentTo("TCP")))),
	))
}

func TestServiceIsLabelledAndSelectsPodsWithKatamaranLabelsOnly(t *testing.T) {
	g := NewWithT(t)

	s := stateless.Service("shop", "demo", api(v1alpha1.Port{Port: 8080}))

	g.Expect(s.Labels).To(Equal(map[string]string{
		"katamaran.io/application":     "shop",
		"katamaran.io/component":       "api",
		"app.kubernetes.io/managed-by": "katamaran",
		"app.kubernetes.io/part-of":    "shop",
	}))
	g.Expect(s.Spec.Selector).To(Equal(map[string]string{
		"katamaran.io/application": "shop",
		"katamaran.io/component":   "api",
	}))
}
