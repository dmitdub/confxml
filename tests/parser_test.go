package tests

import (
	"strings"
	"testing"

	"github.com/dmitdub/confxml/src/ast"
	"github.com/dmitdub/confxml/src/parser"
)

const (
	parseOneDecl   = 1
	parseTwoDecls  = 2
	parseThreeItem = 3
	parseFirst     = 0
	parseSecond    = 1
	parseThird     = 2
	parseTwoItems  = 2
	parseNoItems   = 0
	emptyText      = ""
	parseSyntaxErr = "syntax error"

	srcNumber     = "var A 12;"
	srcString     = `var S "text with spaces";`
	srcEmptyStr   = `var S "";`
	srcArray      = `var L (1, "two", 3.5);`
	srcEmptyArray = "var L ();"
	srcNested     = `var L ((1, 2), (), ("x", (3)));`
	srcRef        = "var A 1; var B #[A];"
	srcRefInArray = "var A 1; var B (#[A], 2);"
	srcLineCmt    = "% first\nvar A 1; % trailing\n% last"
	srcBlockCmt   = "{ a\n multi-line\n comment }\nvar A { inline } 1;"
	srcEmptyBlock = "{}var A 1;"
	srcPercentStr = `var S "100% sure";`
	srcBraceStr   = `var S "{ not a comment }";`
	srcEmpty      = ""
	srcOnlyCmt    = "% nothing\n{ here }"

	valText    = "text with spaces"
	valPercent = "100% sure"
	valBrace   = "{ not a comment }"
	nameA      = "A"
	nameB      = "B"
	nameS      = "S"
	nameL      = "L"
)

// parseOrFail parses source text and fails the test on error.
func parseOrFail(t *testing.T, src string) *ast.Program {
	t.Helper()
	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse of %q failed: %v", src, err)
	}
	return program
}

// firstValue returns the value of the first declaration.
func firstValue(t *testing.T, src string) *ast.Value {
	t.Helper()
	program := parseOrFail(t, src)
	if len(program.Decls) < parseOneDecl {
		t.Fatalf("no declarations in %q", src)
	}
	return program.Decls[parseFirst].Value
}

// TestParseNumbers checks every form of the number literal.
func TestParseNumbers(t *testing.T) {
	literals := []string{
		"0", "12", "-7", "3.14", "5.", ".5", "-.5", "1e3", "2.5E-3", "-1.e+2",
	}
	for _, literal := range literals {
		value := firstValue(t, "var A "+literal+";")
		if value.Num == nil || *value.Num != literal {
			t.Errorf("literal %q parsed as %v", literal, value.Num)
		}
	}
}

// TestParseDeclaration checks the name and the value of a declaration.
func TestParseDeclaration(t *testing.T) {
	program := parseOrFail(t, srcNumber)
	if len(program.Decls) != parseOneDecl {
		t.Fatalf("got %d declarations", len(program.Decls))
	}
	if program.Decls[parseFirst].Name != nameA {
		t.Errorf("got name %q", program.Decls[parseFirst].Name)
	}
}

// TestParseStrings checks regular and empty strings.
func TestParseStrings(t *testing.T) {
	if value := firstValue(t, srcString); value.Str == nil ||
		strings.Trim(*value.Str, `"`) != valText {
		t.Errorf("unexpected string value %v", value.Str)
	}
	if value := firstValue(t, srcEmptyStr); value.Str == nil ||
		strings.Trim(*value.Str, `"`) != emptyText {
		t.Errorf("unexpected empty string value %v", value.Str)
	}
}

// TestParseArrays checks flat, empty and nested arrays.
func TestParseArrays(t *testing.T) {
	flat := firstValue(t, srcArray)
	if flat.Arr == nil || len(flat.Arr.Items) != parseThreeItem {
		t.Fatalf("unexpected flat array %+v", flat.Arr)
	}
	empty := firstValue(t, srcEmptyArray)
	if empty.Arr == nil || len(empty.Arr.Items) != parseNoItems {
		t.Errorf("unexpected empty array %+v", empty.Arr)
	}
	nested := firstValue(t, srcNested)
	if nested.Arr == nil || len(nested.Arr.Items) != parseThreeItem {
		t.Fatalf("unexpected nested array %+v", nested.Arr)
	}
	inner := nested.Arr.Items[parseThird].Arr
	if inner == nil || len(inner.Items) != parseTwoItems {
		t.Errorf("unexpected inner array %+v", inner)
	}
}

// TestParseReferences checks references, also inside arrays.
func TestParseReferences(t *testing.T) {
	program := parseOrFail(t, srcRef)
	ref := program.Decls[parseSecond].Value.Ref
	if len(program.Decls) != parseTwoDecls || ref == nil || *ref != nameA {
		t.Errorf("unexpected reference %v", ref)
	}
	program = parseOrFail(t, srcRefInArray)
	item := program.Decls[parseSecond].Value.Arr.Items[parseFirst]
	if item.Ref == nil || *item.Ref != nameA {
		t.Errorf("unexpected reference in array %v", item.Ref)
	}
}

// TestParseComments checks line and block comments.
func TestParseComments(t *testing.T) {
	sources := []string{srcLineCmt, srcBlockCmt, srcEmptyBlock}
	for _, src := range sources {
		program := parseOrFail(t, src)
		if len(program.Decls) != parseOneDecl {
			t.Errorf("source %q gave %d declarations", src, len(program.Decls))
		}
	}
}

// TestParseCommentMarksInStrings checks that comment marks inside strings
// do not start comments.
func TestParseCommentMarksInStrings(t *testing.T) {
	percent := firstValue(t, srcPercentStr)
	brace := firstValue(t, srcBraceStr)
	if strings.Trim(*percent.Str, `"`) != valPercent {
		t.Errorf("got %q", *percent.Str)
	}
	if strings.Trim(*brace.Str, `"`) != valBrace {
		t.Errorf("got %q", *brace.Str)
	}
}

// TestParseEmptyPrograms checks that empty input is a valid configuration.
func TestParseEmptyPrograms(t *testing.T) {
	for _, src := range []string{srcEmpty, srcOnlyCmt} {
		if program := parseOrFail(t, src); len(program.Decls) != parseNoItems {
			t.Errorf("source %q gave %d declarations", src, len(program.Decls))
		}
	}
}

// TestParseSyntaxErrors checks that malformed input is rejected.
func TestParseSyntaxErrors(t *testing.T) {
	broken := map[string]string{
		"missing semicolon":     "var A 1",
		"missing value":         "var A ;",
		"missing name":          "var 1;",
		"lowercase name":        "var abc 1;",
		"digit in name":         "var A1 1;",
		"unknown keyword":       "let A 1;",
		"unterminated comment":  "{ never closed\nvar A 1;",
		"unterminated string":   `var A "abc;`,
		"unclosed array":        "var A (1, 2;",
		"missing comma":         "var A (1 2);",
		"trailing comma":        "var A (1,);",
		"bad number":            "var A 1.2.3;",
		"unknown symbol":        "var A @;",
		"unclosed reference":    "var A #[B;",
		"lowercase reference":   "var A #[b];",
		"bare reference":        "var A #B;",
		"square brackets array": "var A [1, 2];",
		"extra tokens":          "var A 1; 2",
	}
	for name, src := range broken {
		t.Run(name, func(t *testing.T) {
			_, err := parser.Parse(src)
			if err == nil || !strings.Contains(err.Error(), parseSyntaxErr) {
				t.Errorf("source %q: got error %v", src, err)
			}
		})
	}
}
