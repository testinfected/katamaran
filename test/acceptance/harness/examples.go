//go:build acceptance

package harness

import (
	"fmt"

	"github.com/cucumber/godog"
)

// Columns are the columns a table of T can have, and how each reads a T.
type Columns[T any] map[string]func(T) string

// Examples are the Ts a table describes, one per row, on the columns the
// table has.
type Examples[T any] struct {
	Table
	columns Columns[T]
}

// NewExamples reads a table of what, whose columns must be known.
func NewExamples[T any](what string, table *godog.Table, columns Columns[T]) (Examples[T], error) {
	t, err := ReadTable(table)
	if err != nil {
		return Examples[T]{}, err
	}
	if err := t.OnlyColumns(func(c string) bool { _, ok := columns[c]; return ok }); err != nil {
		return Examples[T]{}, fmt.Errorf("table of %s: %w", what, err)
	}
	return Examples[T]{Table: t, columns: columns}, nil
}

// Expected returns the rows of the table.
func (e Examples[T]) Expected() []map[string]string {
	return e.Rows
}

// Of reads items on the columns of the table, to compare them with it.
func (e Examples[T]) Of(items []T) []map[string]string {
	rows := make([]map[string]string, 0, len(items))
	for _, item := range items {
		row := map[string]string{}
		for _, c := range e.Columns {
			row[c] = e.columns[c](item)
		}
		rows = append(rows, row)
	}
	return rows
}
