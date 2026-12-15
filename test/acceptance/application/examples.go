//go:build acceptance

package application

import (
	"fmt"
	"strconv"

	"github.com/cucumber/godog"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// examples are the components a table describes, one per row: the name and
// type of a component, and its properties in the other columns. An empty
// cell leaves its property out.
type examples struct {
	harness.Table
}

// properties are the columns of the properties of a component, and how each
// reads its value.
var properties = map[string]func(string) (any, error){
	"image":    text,
	"replicas": number,
	"port":     port,
}

func newExamples(table *godog.Table) (examples, error) {
	t, err := harness.ReadTable(table)
	if err != nil {
		return examples{}, err
	}
	err = t.OnlyColumns(func(c string) bool {
		_, property := properties[c]
		return c == "name" || c == "type" || property
	})
	if err != nil {
		return examples{}, fmt.Errorf("table of components: %w", err)
	}
	return examples{t}, nil
}

// components returns the components of the table, as plain YAML.
func (e examples) components() ([]any, error) {
	components := make([]any, 0, len(e.Rows))
	for _, row := range e.Rows {
		component, err := componentOf(row)
		if err != nil {
			return nil, err
		}
		components = append(components, component)
	}
	return components, nil
}

// componentOf returns the component of a row.
func componentOf(row map[string]string) (map[string]any, error) {
	component := map[string]any{"name": row["name"], "type": row["type"]}
	props := map[string]any{}
	for column, read := range properties {
		value := row[column]
		if value == "" {
			continue
		}
		v, err := read(value)
		if err != nil {
			return nil, fmt.Errorf("component %q, %s: %w", row["name"], column, err)
		}
		props[propertyName(column)] = v
	}
	component["properties"] = props
	return component, nil
}

// port reads a port number as the one port of a component.
func port(value string) (any, error) {
	n, err := number(value)
	if err != nil {
		return nil, err
	}
	return []any{map[string]any{"port": n}}, nil
}

// propertyName returns the property a column sets: the port column sets the
// list of ports.
func propertyName(column string) string {
	if column == "port" {
		return "ports"
	}
	return column
}

func text(value string) (any, error) {
	return value, nil
}

func number(value string) (any, error) {
	n, err := strconv.Atoi(value)
	if err != nil {
		return nil, fmt.Errorf("%q isn't a number", value)
	}
	return n, nil
}
