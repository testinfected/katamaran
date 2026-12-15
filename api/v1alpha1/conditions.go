package v1alpha1

// The conditions of an Application, as tools built on kstatus read them
// (ADR-0016).
const (
	// ReadyCondition is true when every component of the Application is
	// ready. It is always present.
	ReadyCondition = "Ready"
)

// The reasons of the Ready condition.
const (
	// ComponentsReadyReason says that every component is ready.
	ComponentsReadyReason = "ComponentsReady"
	// ComponentsNotReadyReason says that some components are not ready.
	ComponentsNotReadyReason = "ComponentsNotReady"
)
