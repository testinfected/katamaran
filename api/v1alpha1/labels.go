package v1alpha1

// Manager is the name Katamaran manages resources under: their field manager,
// and the value of their app.kubernetes.io/managed-by label.
const Manager = "katamaran"

// The labels of the resources Katamaran creates for a component. Selectors
// only use the application and component labels, which are Katamaran's own:
// a Deployment's selector can't change once it exists.
const (
	// ApplicationLabel holds the name of the Application of a resource.
	ApplicationLabel = Group + "/application"
	// ComponentLabel holds the name of the component of a resource.
	ComponentLabel = Group + "/component"
	// ManagedByLabel holds Manager, the tool that manages a resource.
	ManagedByLabel = "app.kubernetes.io/managed-by"
	// PartOfLabel holds the name of the Application a resource is part of.
	PartOfLabel = "app.kubernetes.io/part-of"
)
