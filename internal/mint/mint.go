// Package mint makes test data: a test states only the facts that matter to
// it, and a recipe derives the rest.
package mint

import "slices"

// Attribute is something a test can say about a T: its value is a V. Each
// attribute is its own, told apart by its address.
type Attribute[T, V any] struct {
	_ byte // not empty, so that two attributes never share an address
}

// NewAttribute returns an attribute of a T, whose value is a V.
func NewAttribute[T, V any]() *Attribute[T, V] {
	return &Attribute[T, V]{}
}

// Facts are what a test said about the T to mint.
type Facts[T any] struct {
	given map[any]any
}

// Get returns the value given to attribute a, or otherwise when none was.
func (f *Facts[T]) Get[V any](a *Attribute[T, V], otherwise V) V {
	if value, ok := f.given[a]; ok {
		return value.(V)
	}
	return otherwise
}

// Given tells whether a value was given to attribute a, even its zero value.
func (f *Facts[T]) Given[V any](a *Attribute[T, V]) bool {
	_, ok := f.given[a]
	return ok
}

// Recipe makes a T from the facts, deriving what they leave out.
type Recipe[T any] func(*Facts[T]) T

// Order is what a test asks the mint for: a T made by a recipe.
type Order[T any] struct {
	recipe Recipe[T]
	facts  []func(*Facts[T])
}

// A returns an order for a T made by recipe.
func A[T any](recipe Recipe[T]) Order[T] {
	return Order[T]{recipe: recipe}
}

// The methods of an order read as a sentence about the T: That for an
// attribute named by a verb, ThatHas for one named by a noun, ThatIs for a
// state, and And, AndHas and AndIs for the same after the first clause,
// such as aDeployment.That(wants, 2).AndHas(available, 1). Each returns a
// new order. Order o is left unchanged, so orders can be shared and
// branched.

// That returns the order, which also gives the value of attribute a, named
// by a verb.
func (o Order[T]) That[V any](a *Attribute[T, V], value V) Order[T] {
	return o.with(a, value)
}

// And is That, after the first clause.
func (o Order[T]) And[V any](a *Attribute[T, V], value V) Order[T] {
	return o.with(a, value)
}

// ThatHas returns the order, which also gives the value of attribute a,
// named by a noun.
func (o Order[T]) ThatHas[V any](a *Attribute[T, V], value V) Order[T] {
	return o.with(a, value)
}

// AndHas is ThatHas, after the first clause.
func (o Order[T]) AndHas[V any](a *Attribute[T, V], value V) Order[T] {
	return o.with(a, value)
}

// State is a named combination of facts about a T, such as a Deployment
// that is half available.
type State[T any] func(Order[T]) Order[T]

// ThatIs returns the order, which also gives the facts of state s.
func (o Order[T]) ThatIs(s State[T]) Order[T] {
	return s(o)
}

// AndIs is ThatIs, after the first clause.
func (o Order[T]) AndIs(s State[T]) Order[T] {
	return s(o)
}

// with returns a new order, which also gives the value of attribute a.
func (o Order[T]) with[V any](a *Attribute[T, V], value V) Order[T] {
	o.facts = append(slices.Clone(o.facts), func(f *Facts[T]) { f.given[a] = value })
	return o
}

// Mint makes the T of order o.
func Mint[T any](o Order[T]) T {
	facts := &Facts[T]{given: map[any]any{}}
	for _, fact := range o.facts {
		fact(facts)
	}
	return o.recipe(facts)
}
