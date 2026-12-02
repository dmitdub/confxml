// Package model describes the values of the educational configuration
// language after translation-time evaluation.
package model

// Kind is the kind of a configuration value.
type Kind int

const (
	// KindNumber is a numeric value kept in its source form.
	KindNumber Kind = iota
	// KindString is a string value without surrounding quotes.
	KindString
	// KindArray is an ordered list of values.
	KindArray
)

// Value is a fully evaluated configuration value.
type Value struct {
	Kind  Kind
	Text  string
	Items []Value
}

// Constant is a named translation-time constant with its value.
type Constant struct {
	Name  string
	Value Value
}

// NewNumber creates a numeric value from its source text.
func NewNumber(text string) Value {
	return Value{Kind: KindNumber, Text: text}
}

// NewString creates a string value.
func NewString(text string) Value {
	return Value{Kind: KindString, Text: text}
}

// NewArray creates an array value from the given items.
func NewArray(items []Value) Value {
	return Value{Kind: KindArray, Items: items}
}
