package stateless_test

import (
	"testing"

	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	"k8s.io/utils/ptr"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component/stateless"
)

// deployment returns a Deployment at generation 2 that asks for replicas,
// with the status its controller wrote.
func deployment(replicas int32, status apps.DeploymentStatus) *apps.Deployment {
	return &apps.Deployment{
		Generation: 2,
		Spec:       apps.DeploymentSpec{Replicas: ptr.To(replicas)},
		Status:     status,
	}
}

// rolledOut is the status of a Deployment at generation 2 whose replicas
// all run its latest template, available of them.
func rolledOut(replicas, available int32) apps.DeploymentStatus {
	return apps.DeploymentStatus{
		ObservedGeneration: 2,
		Replicas:           replicas,
		UpdatedReplicas:    replicas,
		AvailableReplicas:  available,
	}
}

func TestStatusIsNamedAfterTheComponent(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(web(nil), deployment(2, rolledOut(2, 2)))

	g.Expect(status.Name).To(Equal("web"))
}

func TestComponentIsReadyWhenEveryReplicaIsUpdatedAndAvailable(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(web(nil), deployment(2, rolledOut(2, 2)))

	g.Expect(status.Ready).To(BeTrue())
}

func TestComponentIsNotReadyWhileSomeReplicasAreUnavailable(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(web(nil), deployment(2, rolledOut(2, 1)))

	g.Expect(status.Ready).To(BeFalse())
}

func TestComponentNotReadySaysHowManyOfItsReplicasAreReady(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(web(nil), deployment(2, rolledOut(2, 1)))

	g.Expect(status.Message).To(Equal("1 of 2 replicas ready"))
}

func TestComponentReportsItsReplicasAsAvailableOverDesired(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(web(nil), deployment(2, rolledOut(2, 1)))

	g.Expect(status.Details).To(HaveKeyWithValue("replicas", "1/2"))
}

func TestExposedComponentReportsTheAddressOfItsService(t *testing.T) {
	g := NewWithT(t)
	d := deployment(1, rolledOut(1, 1))
	d.Namespace = "demo"

	status := stateless.Status(api(v1alpha1.Port{Port: 8080}), d)

	g.Expect(status.Details).To(HaveKeyWithValue("address", "api.demo.svc.cluster.local"))
}

func TestComponentWithoutPortsReportsNoAddress(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(web(nil), deployment(1, rolledOut(1, 1)))

	g.Expect(status.Details).NotTo(HaveKey("address"))
}

func TestComponentReadyHasNoMessage(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(web(nil), deployment(2, rolledOut(2, 2)))

	g.Expect(status.Message).To(BeEmpty())
}

func TestComponentIsNotReadyBeforeTheDeploymentControllerSawTheLatestGeneration(t *testing.T) {
	g := NewWithT(t)
	previous := rolledOut(2, 2)
	previous.ObservedGeneration = 1

	status := stateless.Status(web(nil), deployment(2, previous))

	g.Expect(status.Ready).To(BeFalse())
}

func TestComponentIsNotReadyWhilePodsOfAnOlderTemplateRemain(t *testing.T) {
	g := NewWithT(t)
	rollingOut := rolledOut(2, 2)
	rollingOut.Replicas = 3

	status := stateless.Status(web(nil), deployment(2, rollingOut))

	g.Expect(status.Ready).To(BeFalse())
}

func TestComponentScaledToZeroIsReadyOnceItsPodsAreGone(t *testing.T) {
	g := NewWithT(t)

	status := stateless.Status(web(nil), deployment(0, rolledOut(0, 0)))

	g.Expect(status.Ready).To(BeTrue())
}
