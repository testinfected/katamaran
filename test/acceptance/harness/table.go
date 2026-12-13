//go:build acceptance

package harness

import (
	"errors"
	"fmt"

	"github.com/cucumber/godog"
)

// Table is a Gherkin table with a header row: its columns, and one map per
// row from column to value.
type Table struct {
	Columns []string
	Rows    []map[string]string
}

// ReadTable reads a Gherkin table with a header row.
func ReadTable(table *godog.Table) (Table, error) {
	if len(table.Rows) < 1 {
		return Table{}, errors.New("the table has no header row")
	}
	var t Table
	for _, c := range table.Rows[0].Cells {
		t.Columns = append(t.Columns, c.Value)
	}
	for _, r := range table.Rows[1:] {
		row := map[string]string{}
		for i, c := range r.Cells {
			row[t.Columns[i]] = c.Value
		}
		t.Rows = append(t.Rows, row)
	}
	return t, nil
}

// OnlyColumns checks that every column of the table is known, so a mistake
// in a fixture fails at once rather than after a wait.
func (t Table) OnlyColumns(known func(column string) bool) error {
	for _, c := range t.Columns {
		if !known(c) {
			return fmt.Errorf("unknown column %q", c)
		}
	}
	return nil
}
