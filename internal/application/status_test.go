package application

import (
	"testing"
	"time"

	. "github.com/onsi/gomega"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// shop returns the Application shop at generation 3, with conditions.
func shop(conditions ...meta.Condition) *v1alpha1.Application {
	return &v1alpha1.Application{
		Name:       "shop",
		Generation: 3,
		Status:     v1alpha1.ApplicationStatus{Conditions: conditions},
	}
}

func readyComponent(name string) v1alpha1.ComponentStatus {
	return v1alpha1.ComponentStatus{Name: name, Ready: true}
}

func notReadyComponent(name string) v1alpha1.ComponentStatus {
	return v1alpha1.ComponentStatus{Name: name}
}

func TestStatusDescribesTheGenerationOfTheApplication(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []v1alpha1.ComponentStatus{readyComponent("web")})

	g.Expect(s.ObservedGeneration).To(BeEquivalentTo(3))
	g.Expect(s.Conditions).To(HaveExactElements(HaveField("ObservedGeneration", BeEquivalentTo(3))))
}

func TestStatusReportsTheComponents(t *testing.T) {
	g := NewWithT(t)
	components := []v1alpha1.ComponentStatus{readyComponent("web"), notReadyComponent("mailer")}

	s := status(shop(), components)

	g.Expect(s.Components).To(Equal(components))
}

func TestApplicationIsReadyWhenAllItsComponentsAre(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []v1alpha1.ComponentStatus{readyComponent("web"), readyComponent("mailer")})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionTrue)),
		HaveField("Reason", Equal(v1alpha1.ComponentsReadyReason)),
	)))
}

func TestApplicationIsNotReadyWhileAComponentIsNot(t *testing.T) {
	g := NewWithT(t)

	s := status(shop(), []v1alpha1.ComponentStatus{notReadyComponent("web"), readyComponent("cache"), notReadyComponent("mailer")})

	g.Expect(apimeta.FindStatusCondition(s.Conditions, v1alpha1.ReadyCondition)).To(HaveValue(And(
		HaveField("Status", Equal(meta.ConditionFalse)),
		HaveField("Reason", Equal(v1alpha1.ComponentsNotReadyReason)),
		HaveField("Message", Equal("Components not ready: web, mailer")),
	)))
}

func TestReadyKeepsItsTransitionTimeWhileItsStatusHolds(t *testing.T) {
	g := NewWithT(t)
	since := meta.NewTime(time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC))
	app := shop(meta.Condition{
		Type:               v1alpha1.ReadyCondition,
		Status:             meta.ConditionTrue,
		LastTransitionTime: since,
	})

	s := status(app, []v1alpha1.ComponentStatus{readyComponent("web")})

	g.Expect(s.Conditions).To(HaveExactElements(HaveField("LastTransitionTime", Equal(since))))
}

func TestStatusLeavesTheConditionsOfTheApplicationUnchanged(t *testing.T) {
	g := NewWithT(t)
	app := shop(meta.Condition{Type: v1alpha1.ReadyCondition, Status: meta.ConditionTrue})

	status(app, []v1alpha1.ComponentStatus{notReadyComponent("web")})

	g.Expect(app.Status.Conditions).To(HaveExactElements(HaveField("Status", Equal(meta.ConditionTrue))))
}
