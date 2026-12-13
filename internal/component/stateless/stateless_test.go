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
