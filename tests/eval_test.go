package tests

import (
	"reflect"
	"strings"
	"testing"

	"github.com/alecthomas/participle/v2/lexer"

	"github.com/dmitdub/confxml/src/ast"
	"github.com/dmitdub/confxml/src/eval"
	"github.com/dmitdub/confxml/src/model"
)

const (
	evalA        = "A"
	evalB        = "B"
	evalNum      = "42"
	evalFloat    = "-1.5e3"
	evalQuoted   = `"some text"`
	evalPlain    = "some text"
	evalHuge     = "1e999"
	evalWantTwo  = 2
	evalFirst    = 0
	evalSecond   = 1
	evalNoValues = 0
	evalLine     = 3
	evalColumn   = 5
	evalPosition = "3:5: "
)

// testPos returns the position attached to every test syntax node.
func testPos() lexer.Position {
	return lexer.Position{Line: evalLine, Column: evalColumn}
}

// numNode builds a numeric syntax node.
func numNode(text string) *ast.Value {
	return &ast.Value{Pos: testPos(), Num: &text}
}

// strNode builds a quoted string syntax node.
func strNode(text string) *ast.Value {
	return &ast.Value{Pos: testPos(), Str: &text}
}

// refNode builds a constant reference syntax node.
func refNode(name string) *ast.Value {
	return &ast.Value{Pos: testPos(), Ref: &name}
}

// arrNode builds an array syntax node.
func arrNode(items ...*ast.Value) *ast.Value {
	return &ast.Value{Pos: testPos(), Arr: &ast.Array{Items: items}}
}

// declNode builds a declaration located at the test position.
func declNode(name string, value *ast.Value) *ast.Decl {
	return &ast.Decl{Pos: testPos(), Name: name, Value: value}
}

// declItem builds a declaration program item.
func declItem(name string, value *ast.Value) *ast.Item {
	return &ast.Item{Decl: declNode(name, value)}
}

// valItem builds a top-level value program item.
func valItem(value *ast.Value) *ast.Item {
	return &ast.Item{Value: value}
}

// evalOrFail evaluates program items and fails the test on error.
func evalOrFail(t *testing.T, items ...*ast.Item) []model.Value {
	t.Helper()
	got, err := eval.Evaluate(&ast.Program{Items: items})
	if err != nil {
		t.Fatalf("evaluation failed: %v", err)
	}
	return got
}

// TestEvaluateLiterals checks numbers, strings and arrays.
func TestEvaluateLiterals(t *testing.T) {
	cases := []struct {
		name  string
		input *ast.Value
		want  model.Value
	}{
		{"integer", numNode(evalNum), model.NewNumber(evalNum)},
		{"float", numNode(evalFloat), model.NewNumber(evalFloat)},
		{"string", strNode(evalQuoted), model.NewString(evalPlain)},
		{"empty array", arrNode(), model.NewArray([]model.Value{})},
		{"nested array", arrNode(numNode(evalNum), arrNode(strNode(evalQuoted))),
			model.NewArray([]model.Value{
				model.NewNumber(evalNum),
				model.NewArray([]model.Value{model.NewString(evalPlain)}),
			})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := evalOrFail(t, valItem(tc.input))
			if !reflect.DeepEqual(got[evalFirst], tc.want) {
				t.Errorf("got %+v, want %+v", got[evalFirst], tc.want)
			}
		})
	}
}

// TestEvaluateReferences checks that references are substituted.
func TestEvaluateReferences(t *testing.T) {
	got := evalOrFail(t,
		declItem(evalA, arrNode(numNode(evalNum))),
		valItem(arrNode(refNode(evalA), refNode(evalA))),
	)
	inner := model.NewArray([]model.Value{model.NewNumber(evalNum)})
	want := model.NewArray([]model.Value{inner, inner})
	if !reflect.DeepEqual(got[evalFirst], want) {
		t.Errorf("got %+v, want %+v", got[evalFirst], want)
	}
}

// TestEvaluateConstantsUseConstants checks a constant built from another.
func TestEvaluateConstantsUseConstants(t *testing.T) {
	got := evalOrFail(t,
		declItem(evalA, numNode(evalNum)),
		declItem(evalB, arrNode(refNode(evalA))),
		valItem(refNode(evalB)),
	)
	want := model.NewArray([]model.Value{model.NewNumber(evalNum)})
	if !reflect.DeepEqual(got[evalFirst], want) {
		t.Errorf("got %+v, want %+v", got[evalFirst], want)
	}
}

// TestEvaluateDeclarationsAreNotPrinted checks that declarations alone
// produce no output values.
func TestEvaluateDeclarationsAreNotPrinted(t *testing.T) {
	got := evalOrFail(t, declItem(evalA, numNode(evalNum)))
	if len(got) != evalNoValues {
		t.Errorf("got %d values, want %d", len(got), evalNoValues)
	}
}

// TestEvaluateKeepsOrder checks the order of the output values.
func TestEvaluateKeepsOrder(t *testing.T) {
	got := evalOrFail(t,
		valItem(strNode(evalQuoted)),
		declItem(evalA, numNode(evalNum)),
		valItem(refNode(evalA)),
	)
	if len(got) != evalWantTwo {
		t.Fatalf("got %d values, want %d", len(got), evalWantTwo)
	}
	if got[evalFirst].Kind != model.KindString || got[evalSecond].Kind != model.KindNumber {
		t.Errorf("unexpected order: %+v", got)
	}
}

// TestEvaluateErrors checks diagnostics with their position.
func TestEvaluateErrors(t *testing.T) {
	cases := []struct {
		name  string
		items []*ast.Item
		want  string
	}{
		{"undefined", []*ast.Item{valItem(refNode(evalB))},
			evalPosition + `undefined constant "B"`},
		{"undefined in declaration", []*ast.Item{declItem(evalA, refNode(evalB))},
			evalPosition + `undefined constant "B"`},
		{"self reference", []*ast.Item{declItem(evalA, refNode(evalA))},
			evalPosition + `undefined constant "A"`},
		{"inside array", []*ast.Item{valItem(arrNode(refNode(evalB)))},
			evalPosition + `undefined constant "B"`},
		{"declared after use", []*ast.Item{
			valItem(refNode(evalA)), declItem(evalA, numNode(evalNum)),
		}, evalPosition + `undefined constant "A"`},
		{"duplicate", []*ast.Item{
			declItem(evalA, numNode(evalNum)), declItem(evalA, numNode(evalNum)),
		}, evalPosition + `constant "A" is already declared`},
		{"out of range", []*ast.Item{valItem(numNode(evalHuge))},
			evalPosition + `invalid number "1e999"`},
		{"empty value", []*ast.Item{valItem(&ast.Value{Pos: testPos()})},
			evalPosition + "value is missing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := eval.Evaluate(&ast.Program{Items: tc.items})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got error %v, want it to contain %q", err, tc.want)
			}
		})
	}
}
