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

// evalOrFail evaluates declarations and fails the test on error.
func evalOrFail(t *testing.T, decls ...*ast.Decl) []model.Constant {
	t.Helper()
	got, err := eval.Evaluate(&ast.Program{Decls: decls})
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
			got := evalOrFail(t, declNode(evalA, tc.input))
			if !reflect.DeepEqual(got[0].Value, tc.want) {
				t.Errorf("got %+v, want %+v", got[0].Value, tc.want)
			}
		})
	}
}

// TestEvaluateReferences checks that references are substituted.
func TestEvaluateReferences(t *testing.T) {
	got := evalOrFail(t,
		declNode(evalA, arrNode(numNode(evalNum))),
		declNode(evalB, arrNode(refNode(evalA), refNode(evalA))),
	)
	inner := model.NewArray([]model.Value{model.NewNumber(evalNum)})
	want := model.NewArray([]model.Value{inner, inner})
	if !reflect.DeepEqual(got[1].Value, want) {
		t.Errorf("got %+v, want %+v", got[1].Value, want)
	}
}

// TestEvaluateKeepsOrder checks the order and names of constants.
func TestEvaluateKeepsOrder(t *testing.T) {
	got := evalOrFail(t,
		declNode(evalB, numNode(evalNum)),
		declNode(evalA, refNode(evalB)),
	)
	if len(got) != evalWantTwo {
		t.Fatalf("got %d constants, want %d", len(got), evalWantTwo)
	}
	if got[0].Name != evalB || got[1].Name != evalA {
		t.Errorf("unexpected order: %s, %s", got[0].Name, got[1].Name)
	}
}

// TestEvaluateErrors checks diagnostics with their position.
func TestEvaluateErrors(t *testing.T) {
	cases := []struct {
		name  string
		decls []*ast.Decl
		want  string
	}{
		{"undefined", []*ast.Decl{declNode(evalA, refNode(evalB))},
			evalPosition + `undefined constant "B"`},
		{"self reference", []*ast.Decl{declNode(evalA, refNode(evalA))},
			evalPosition + `undefined constant "A"`},
		{"inside array", []*ast.Decl{declNode(evalA, arrNode(refNode(evalB)))},
			evalPosition + `undefined constant "B"`},
		{"duplicate", []*ast.Decl{
			declNode(evalA, numNode(evalNum)), declNode(evalA, numNode(evalNum)),
		}, evalPosition + `constant "A" is already declared`},
		{"out of range", []*ast.Decl{declNode(evalA, numNode(evalHuge))},
			evalPosition + `invalid number "1e999"`},
		{"empty value", []*ast.Decl{declNode(evalA, &ast.Value{Pos: testPos()})},
			evalPosition + "value is missing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := eval.Evaluate(&ast.Program{Decls: tc.decls})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got error %v, want it to contain %q", err, tc.want)
			}
		})
	}
}
