package v1alpha1

import (
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Application describes an application as components that run on
// Kubernetes. Katamaran creates the resources of each component.
//
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories=katamaran
type Application struct {
	meta.TypeMeta   `json:",inline"`
	meta.ObjectMeta `json:"metadata,omitempty"`

	// Spec describes the application.
	Spec ApplicationSpec `json:"spec"`
}

// ApplicationList is a list of Applications.
//
// +kubebuilder:object:root=true
type ApplicationList struct {
	meta.TypeMeta `json:",inline"`
	meta.ListMeta `json:"metadata,omitempty"`

	Items []Application `json:"items"`
}

// ApplicationSpec describes an application.
type ApplicationSpec struct {
	// Components are the parts of the application that run on the cluster.
	Components []Component `json:"components"`
}

// Component is one part of an Application that runs on the cluster. It names
// a component type and gives the values of its parameters.
type Component struct {
	// Name names the component, and the resources created for it.
	Name string `json:"name"`

	// Type is the component type the component is an instance of.
	Type ComponentType `json:"type"`

	// Properties are the values the component gives to the parameters of its
	// type.
	Properties StatelessProperties `json:"properties"`
}

// ComponentType names a component type.
type ComponentType string

// ComponentTypeStateless is the built-in component type for a long-running
// container whose replicas are interchangeable.
const ComponentTypeStateless ComponentType = "stateless"

// StatelessProperties are the properties of a stateless component.
type StatelessProperties struct {
	// Image is the container image to run.
	Image string `json:"image"`

	// Replicas is the number of pods to run, 1 unless given.
	//
	// +optional
	// +kubebuilder:default=1
	Replicas *int32 `json:"replicas,omitempty"`

	// Env are the environment variables of the container.
	//
	// +optional
	// +listType=map
	// +listMapKey=name
	Env []EnvVar `json:"env,omitempty"`
}

// EnvVar is an environment variable of a container.
type EnvVar struct {
	// Name is the name of the variable.
	Name string `json:"name"`

	// Value is the value of the variable, empty unless given.
	//
	// +optional
	Value string `json:"value,omitempty"`
}
