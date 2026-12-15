package application

import (
	"slices"
	"strings"

	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// status returns the status of app once its components report theirs: the
// generation it describes, its conditions and its components. A condition
// keeps its lastTransitionTime unless its status changes (ADR-0016).
func status(app *v1alpha1.Application, components []v1alpha1.ComponentStatus) v1alpha1.ApplicationStatus {
	s := v1alpha1.ApplicationStatus{
		ObservedGeneration: app.Generation,
		Conditions:         slices.Clone(app.Status.Conditions),
		Components:         components,
	}
	apimeta.SetStatusCondition(&s.Conditions, ready(app.Generation, components))
	return s
}

// ready returns the Ready condition of an Application at generation, true
// when all its components are ready.
func ready(generation int64, components []v1alpha1.ComponentStatus) meta.Condition {
	condition := meta.Condition{
		Type:               v1alpha1.ReadyCondition,
		Status:             meta.ConditionTrue,
		ObservedGeneration: generation,
		Reason:             v1alpha1.ComponentsReadyReason,
		Message:            "All components are ready",
	}
	if notReady := notReady(components); len(notReady) > 0 {
		condition.Status = meta.ConditionFalse
		condition.Reason = v1alpha1.ComponentsNotReadyReason
		condition.Message = "Components not ready: " + strings.Join(notReady, ", ")
	}
	return condition
}

// notReady returns the names of the components that are not ready, in
// their order.
func notReady(components []v1alpha1.ComponentStatus) []string {
	var names []string
	for _, c := range components {
		if !c.Ready {
			names = append(names, c.Name)
		}
	}
	return names
}
