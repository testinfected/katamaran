//go:build acceptance

package acceptance

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cucumber/godog"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/yaml"
)

const (
	// managerNamespace is where Katamaran's manager runs.
	managerNamespace = "katamaran-system"
	// applicationDeveloper is the field manager of what the application
	// developer applies.
	applicationDeveloper = "application-developer"
)

var applications = schema.GroupVersionResource{Group: "katamaran.io", Version: "v1alpha1", Resource: "applications"}

// applyApplication applies an Application in the scenario's namespace, as
// `kubectl apply --server-side` does: with server-side apply and strict field
// validation.
func (s *scenario) applyApplication(ctx context.Context, doc *godog.DocString) error {
	var app map[string]any
	if err := yaml.Unmarshal([]byte(doc.Content), &app); err != nil {
		return fmt.Errorf("the Application isn't valid YAML: %w", err)
	}
	metadata, _ := app["metadata"].(map[string]any)
	name, _ := metadata["name"].(string)
	data, err := json.Marshal(app)
	if err != nil {
		return err
	}
	_, err = s.cluster.dynamic.Resource(applications).Namespace(s.namespace).
		Patch(ctx, name, types.ApplyPatchType, data, meta.PatchOptions{
			FieldManager:    applicationDeveloper,
			FieldValidation: meta.FieldValidationStrict,
			Force:           new(true),
		})
	return err
}
