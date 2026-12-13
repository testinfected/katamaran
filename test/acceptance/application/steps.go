//go:build acceptance

// Package application holds the acceptance steps on Applications: what the
// application developer applies.
package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cucumber/godog"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/yaml"

	"github.com/testinfected/katamaran/test/acceptance/harness"
)

// Resource is the resource of Applications, read and written as plain YAML.
var Resource = schema.GroupVersionResource{Group: "katamaran.io", Version: "v1alpha1", Resource: "applications"}

// applicationDeveloper is the field manager of what the application
// developer applies.
const applicationDeveloper = "application-developer"

// Steps are the steps on Applications.
type Steps struct {
	*harness.Scenario
}

// Register registers the steps for a scenario.
func (s Steps) Register(sc *godog.ScenarioContext) {
	sc.Step(`^the application developer applies the Application:$`, s.applyDocument)
	sc.Step(`^the application developer applies the Application "([^"]*)" with the components:$`, s.applyComponents)
}

// applyDocument applies the Application of a YAML document.
func (s Steps) applyDocument(ctx context.Context, doc *godog.DocString) error {
	var app map[string]any
	if err := yaml.Unmarshal([]byte(doc.Content), &app); err != nil {
		return fmt.Errorf("the Application isn't valid YAML: %w", err)
	}
	metadata, _ := app["metadata"].(map[string]any)
	name, _ := metadata["name"].(string)
	return s.apply(ctx, name, app)
}

// applyComponents applies an Application with the components of a table.
func (s Steps) applyComponents(ctx context.Context, name string, table *godog.Table) error {
	examples, err := newExamples(table)
	if err != nil {
		return err
	}
	components, err := examples.components()
	if err != nil {
		return err
	}
	return s.apply(ctx, name, map[string]any{
		"apiVersion": Resource.GroupVersion().String(),
		"kind":       "Application",
		"metadata":   map[string]any{"name": name},
		"spec":       map[string]any{"components": components},
	})
}

// apply applies an Application in the scenario's namespace, as
// `kubectl apply --server-side` does: with server-side apply and strict field
// validation.
func (s Steps) apply(ctx context.Context, name string, app map[string]any) error {
	data, err := json.Marshal(app)
	if err != nil {
		return err
	}
	_, err = s.Cluster.Dynamic.Resource(Resource).Namespace(s.Namespace).
		Patch(ctx, name, types.ApplyPatchType, data, meta.PatchOptions{
			FieldManager:    applicationDeveloper,
			FieldValidation: meta.FieldValidationStrict,
			Force:           new(true),
		})
	return err
}
