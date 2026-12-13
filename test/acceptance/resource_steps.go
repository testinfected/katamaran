//go:build acceptance

package acceptance

import (
	"context"
	"fmt"
	"strconv"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	apps "k8s.io/api/apps/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// expectDeployments checks that the Deployments of the scenario's namespace
// are those of the table, on the columns it has: name, image, replicas or
// owner.
func (s *scenario) expectDeployments(ctx context.Context, table *godog.Table) error {
	want, err := rows(table)
	if err != nil {
		return err
	}
	columns := table.Rows[0].Cells
	return eventually(func(g Gomega) {
		var list apps.DeploymentList
		g.Expect(s.cluster.client.List(ctx, &list, client.InNamespace(s.namespace))).To(Succeed())
		got := make([]map[string]string, 0, len(list.Items))
		for _, d := range list.Items {
			row := map[string]string{}
			for _, c := range columns {
				row[c.Value] = deploymentField(d, c.Value)
			}
			got = append(got, row)
		}
		g.Expect(got).To(ConsistOf(want))
	})
}

func deploymentField(d apps.Deployment, column string) string {
	switch column {
	case "name":
		return d.Name
	case "image":
		if len(d.Spec.Template.Spec.Containers) == 0 {
			return ""
		}
		return d.Spec.Template.Spec.Containers[0].Image
	case "replicas":
		if d.Spec.Replicas == nil {
			return ""
		}
		return strconv.Itoa(int(*d.Spec.Replicas))
	case "owner":
		return owner(d.OwnerReferences)
	default:
		return fmt.Sprintf("<unknown column %q>", column)
	}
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

// rows reads a table with a header row as one map per row.
func rows(table *godog.Table) ([]map[string]string, error) {
	if len(table.Rows) < 1 {
		return nil, fmt.Errorf("the table has no header row")
	}
	header := table.Rows[0].Cells
	var result []map[string]string
	for _, r := range table.Rows[1:] {
		row := map[string]string{}
		for i, c := range r.Cells {
			row[header[i].Value] = c.Value
		}
		result = append(result, row)
	}
	return result, nil
}
