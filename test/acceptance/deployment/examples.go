//go:build acceptance

package deployment

import (
	"fmt"
	"strconv"

	"github.com/cucumber/godog"
	apps "k8s.io/api/apps/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/testinfected/katamaran/test/acceptance/harness"
)

// examples are the Deployments a table describes, one per row, on the
// columns the table has.
type examples struct {
	harness.Table
}

// columns are the columns a table of Deployments can have, and how each
// reads a Deployment.
var columns = map[string]func(apps.Deployment) string{
	"name":     func(d apps.Deployment) string { return d.Name },
	"image":    image,
	"replicas": replicas,
	"owner":    func(d apps.Deployment) string { return owner(d.OwnerReferences) },
}

func newExamples(table *godog.Table) (examples, error) {
	t, err := harness.ReadTable(table)
	if err != nil {
		return examples{}, err
	}
	if err := t.OnlyColumns(func(c string) bool { _, ok := columns[c]; return ok }); err != nil {
		return examples{}, fmt.Errorf("table of Deployments: %w", err)
	}
	return examples{t}, nil
}

// expected returns the Deployments of the table.
func (e examples) expected() []map[string]string {
	return e.Rows
}

// of reads Deployments on the columns of the table, to compare them with it.
func (e examples) of(deployments []apps.Deployment) []map[string]string {
	rows := make([]map[string]string, 0, len(deployments))
	for _, d := range deployments {
		row := map[string]string{}
		for _, c := range e.Columns {
			row[c] = columns[c](d)
		}
		rows = append(rows, row)
	}
	return rows
}

func image(d apps.Deployment) string {
	if len(d.Spec.Template.Spec.Containers) == 0 {
		return ""
	}
	return d.Spec.Template.Spec.Containers[0].Image
}

func replicas(d apps.Deployment) string {
	if d.Spec.Replicas == nil {
		return ""
	}
	return strconv.Itoa(int(*d.Spec.Replicas))
}

// owner returns the controller of an object as Kind/name, or nothing.
func owner(refs []meta.OwnerReference) string {
	for _, ref := range refs {
		if ref.Controller != nil && *ref.Controller {
			return ref.Kind + "/" + ref.Name
		}
	}
	return ""
}
