//go:build acceptance

package harness

import meta "k8s.io/apimachinery/pkg/apis/meta/v1"

// Owner returns the controller of an object as Kind/name, or nothing.
func Owner(obj meta.Object) string {
	for _, ref := range obj.GetOwnerReferences() {
		if ref.Controller != nil && *ref.Controller {
			return ref.Kind + "/" + ref.Name
		}
	}
	return ""
}
