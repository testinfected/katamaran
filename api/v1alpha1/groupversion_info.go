// Package v1alpha1 is the v1alpha1 version of Katamaran's API, in the
// katamaran.io group (ADR-0004).
//
// +kubebuilder:object:generate=true
// +groupName=katamaran.io
package v1alpha1

import (
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// Group is the API group of Katamaran's resources, and the prefix of its
// labels. The +groupName marker above repeats it, as controller-gen only
// reads a literal.
const Group = "katamaran.io"

var (
	// GroupVersion is the group and version of this API.
	GroupVersion = schema.GroupVersion{Group: Group, Version: "v1alpha1"}

	// SchemeBuilder registers the types of this API in a scheme.
	SchemeBuilder = runtime.NewSchemeBuilder(addKnownTypes)

	// AddToScheme adds the types of this API to a scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)

func addKnownTypes(scheme *runtime.Scheme) error {
	scheme.AddKnownTypes(GroupVersion, &Application{}, &ApplicationList{})
	meta.AddToGroupVersion(scheme, GroupVersion)
	return nil
}
