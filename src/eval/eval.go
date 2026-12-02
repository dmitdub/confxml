// Package eval resolves the translation-time constants of the educational
// configuration language.
package eval

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alecthomas/participle/v2/lexer"

	"github.com/dmitdub/confxml/src/ast"
	"github.com/dmitdub/confxml/src/model"
)

const (
	floatBitSize = 64
	quoteMark    = `"`
)

// evaluator keeps the constants declared so far and the output values.
type evaluator struct {
	table  map[string]model.Value
	output []model.Value
}

// Evaluate processes the program in order: declarations register constants
// and are not printed, top-level values are evaluated, with every constant
// reference replaced by its value, and returned for the output.
func Evaluate(program *ast.Program) ([]model.Value, error) {
	ev := &evaluator{table: map[string]model.Value{}}
	for _, item := range program.Items {
		if err := ev.item(item); err != nil {
			return nil, err
		}
	}
	return ev.output, nil
}

// item handles one declaration or one top-level value.
func (ev *evaluator) item(item *ast.Item) error {
	if item.Decl != nil {
		return ev.declare(item.Decl)
	}
	value, err := ev.value(item.Value)
	if err != nil {
		return err
	}
	ev.output = append(ev.output, value)
	return nil
}

// declare evaluates the value of a declaration and registers the constant.
func (ev *evaluator) declare(decl *ast.Decl) error {
	if _, exists := ev.table[decl.Name]; exists {
		return errorAt(decl.Pos, "constant %q is already declared", decl.Name)
	}
	value, err := ev.value(decl.Value)
	if err != nil {
		return err
	}
	ev.table[decl.Name] = value
	return nil
}

// value evaluates a single syntax tree value.
func (ev *evaluator) value(node *ast.Value) (model.Value, error) {
	switch {
	case node.Num != nil:
		return number(node)
	case node.Str != nil:
		return model.NewString(strings.Trim(*node.Str, quoteMark)), nil
	case node.Arr != nil:
		return ev.array(node.Arr)
	case node.Ref != nil:
		return ev.lookup(node)
	}
	return model.Value{}, errorAt(node.Pos, "value is missing")
}

// array evaluates every item of an array.
func (ev *evaluator) array(arr *ast.Array) (model.Value, error) {
	items := make([]model.Value, 0, len(arr.Items))
	for _, item := range arr.Items {
		value, err := ev.value(item)
		if err != nil {
			return model.Value{}, err
		}
		items = append(items, value)
	}
	return model.NewArray(items), nil
}

// lookup evaluates a constant reference #[NAME].
func (ev *evaluator) lookup(node *ast.Value) (model.Value, error) {
	value, found := ev.table[*node.Ref]
	if !found {
		return model.Value{}, errorAt(node.Pos, "undefined constant %q", *node.Ref)
	}
	return value, nil
}

// number checks that the numeric literal fits into a float64.
func number(node *ast.Value) (model.Value, error) {
	if _, err := strconv.ParseFloat(*node.Num, floatBitSize); err != nil {
		return model.Value{}, errorAt(node.Pos, "invalid number %q", *node.Num)
	}
	return model.NewNumber(*node.Num), nil
}

// errorAt builds an error message prefixed with line and column.
func errorAt(pos lexer.Position, format string, args ...any) error {
	return fmt.Errorf("%d:%d: %s", pos.Line, pos.Column, fmt.Sprintf(format, args...))
}
