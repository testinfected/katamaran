// Package scheme holds the scheme of the types Katamaran reads and writes:
// the Kubernetes built-in types and Katamaran's API.
package scheme

import (
	"k8s.io/apimachinery/pkg/runtime"
	client "k8s.io/client-go/kubernetes/scheme"

	"github.com/testinfected/katamaran/api/v1alpha1"
)

// New returns the scheme of the types Katamaran reads and writes.
func New() (*runtime.Scheme, error) {
	scheme := runtime.NewScheme()
	if err := client.AddToScheme(scheme); err != nil {
		return nil, err
	}
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		return nil, err
	}
	return scheme, nil
}
