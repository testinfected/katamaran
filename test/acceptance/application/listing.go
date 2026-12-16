//go:build acceptance

package application

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cucumber/godog"
	. "github.com/onsi/gomega"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// asTable asks the API server to print a list as a Table, as kubectl get
// does.
const asTable = "application/json;as=Table;v=v1;g=meta.k8s.io"

// line is a line of what kubectl get shows: the text of each column, by
// its name in lower case.
type line map[string]string

// lines are the columns of a table of what kubectl get shows.
var lines = harness.Projection[line]{
	"name":  cell("name"),
	"ready": cell("ready"),
}

// cell is how a line shows in the column of a table.
func cell(column string) func(line) string {
	return func(l line) string { return l[column] }
}

// registerListing registers the steps on listing Applications.
func (s Steps) registerListing(sc *godog.ScenarioContext) {
	sc.Step(`^the application developer lists the Applications$`, s.list)
	sc.Step(`^they see:$`, s.expectListing)
}

// list lists the Applications of the namespace, as the application
// developer does with kubectl get.
func (s Steps) list(ctx context.Context) error {
	_, err := s.listing(ctx)
	return err
}

// expectListing waits until listing the Applications shows what the table
// says, in its order. Only the columns of the table are compared.
func (s Steps) expectListing(ctx context.Context, table *godog.Table) error {
	expectations, err := harness.NewExpectations("Applications listed", table, lines)
	if err != nil {
		return err
	}
	return harness.Eventually(func(g Gomega) {
		listing, err := s.listing(ctx)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(listing.columns).To(ContainElements(expectations.Columns), "columns kubectl get shows")
		g.Expect(expectations.Of(listing.lines)).To(Equal(expectations.Expected()), "Applications listed")
	})
}

// listing is what kubectl get shows: its columns and its lines.
type listing struct {
	columns []string
	lines   []line
}

// listing reads the Applications of the namespace as a Table, as kubectl
// get prints them.
func (s Steps) listing(ctx context.Context) (listing, error) {
	path := fmt.Sprintf("/apis/%s/%s/namespaces/%s/%s", Resource.Group, Resource.Version, s.Namespace, Resource.Resource)
	body, err := s.Clientset.Discovery().RESTClient().Get().AbsPath(path).SetHeader("Accept", asTable).DoRaw(ctx)
	if err != nil {
		return listing{}, fmt.Errorf("failed to list the Applications: %w", err)
	}
	var table meta.Table
	if err := json.Unmarshal(body, &table); err != nil {
		return listing{}, fmt.Errorf("failed to read the Applications listed: %w", err)
	}
	var l listing
	for _, c := range table.ColumnDefinitions {
		l.columns = append(l.columns, strings.ToLower(c.Name))
	}
	for _, r := range table.Rows {
		ln := line{}
		for i, c := range l.columns {
			if r.Cells[i] != nil {
				ln[c] = fmt.Sprint(r.Cells[i])
			}
		}
		l.lines = append(l.lines, ln)
	}
	return l, nil
}
