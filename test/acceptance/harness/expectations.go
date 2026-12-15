//go:build acceptance

package harness

import (
	"fmt"

	"github.com/cucumber/godog"
)

// Projection is how a T shows in each column a table of Ts can have.
type Projection[T any] map[string]func(T) string

// Expectations are the Ts a table says the cluster holds, one per row, on
// the columns the table has: the table of a Then step.
type Expectations[T any] struct {
	Table
	projection Projection[T]
}

// NewExpectations reads a table of what, whose columns must all be in
// projection.
func NewExpectations[T any](what string, table *godog.Table, projection Projection[T]) (Expectations[T], error) {
	t, err := ReadTable(table)
	if err != nil {
		return Expectations[T]{}, err
	}
	if err := t.OnlyColumns(func(c string) bool { _, ok := projection[c]; return ok }); err != nil {
		return Expectations[T]{}, fmt.Errorf("table of %s: %w", what, err)
	}
	return Expectations[T]{Table: t, projection: projection}, nil
}

// Expected returns the rows of the table.
func (e Expectations[T]) Expected() []map[string]string {
	return e.Rows
}

// Of projects items onto the columns of the table, to compare them with it.
func (e Expectations[T]) Of(items []T) []map[string]string {
	rows := make([]map[string]string, 0, len(items))
	for _, item := range items {
		row := map[string]string{}
		for _, c := range e.Columns {
			row[c] = e.projection[c](item)
		}
		rows = append(rows, row)
	}
	return rows
}
