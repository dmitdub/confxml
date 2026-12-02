package tests

import (
	"strings"
	"testing"

	"github.com/dmitdub/confxml/src/ast"
	"github.com/dmitdub/confxml/src/parser"
)

const (
	parseNoItems    = 0
	parseOneItem    = 1
	parseTwoItems   = 2
	parseThreeItems = 3
	parseSixItems   = 6
	parseFirst      = 0
	parseSecond     = 1
	parseThird      = 2
	parseSyntaxErr  = "syntax error"
	emptyText       = ""
	quoteChar       = `"`

	srcDecl       = "var A 12;"
	srcString     = `"text with spaces"`
	srcEmptyStr   = `""`
	srcArray      = `(1, "two", 3.5)`
	srcEmptyArray = "()"
	srcNested     = `((1, 2), (), ("x", (3)))`
	srcRef        = "var A 1; #[A]"
	srcRefInArray = "var A 1; (#[A], 2)"
	srcLineCmt    = "% first\nvar A 1; % trailing\n1 % last"
	srcBlockCmt   = "{ a\n multi-line\n comment }\nvar A { inline } 1; 2"
	srcEmptyBlock = "{}var A 1; 2"
	srcPercentStr = `"100% sure"`
	srcBraceStr   = `"{ not a comment }"`
	srcTopLevel   = `var A 1; 2 "x" (3) #[A] var B 4;`
	srcSemicolons = `1; 2; (3);`
	srcOnlyCmt    = "% nothing\n{ here }"

	valText    = "text with spaces"
	valPercent = "100% sure"
	valBrace   = "{ not a comment }"
	nameA      = "A"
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

// firstValue returns the first top-level value of the source text.
func firstValue(t *testing.T, src string) *ast.Value {
	t.Helper()
	program := parseOrFail(t, src)
	if len(program.Items) < parseOneItem || program.Items[parseFirst].Value == nil {
		t.Fatalf("no top-level value in %q", src)
	}
	return program.Items[parseFirst].Value
}

// TestParseNumbers checks every form of the number literal.
func TestParseNumbers(t *testing.T) {
	literals := []string{
		"0", "12", "-7", "3.14", "5.", ".5", "-.5", "1e3", "2.5E-3", "-1.e+2",
	}
	for _, literal := range literals {
		value := firstValue(t, literal)
		if value.Num == nil || *value.Num != literal {
			t.Errorf("literal %q parsed as %v", literal, value.Num)
		}
	}
}

// TestParseDeclaration checks the name and the value of a declaration.
func TestParseDeclaration(t *testing.T) {
	program := parseOrFail(t, srcDecl)
	if len(program.Items) != parseOneItem || program.Items[parseFirst].Decl == nil {
		t.Fatalf("unexpected items %+v", program.Items)
	}
	decl := program.Items[parseFirst].Decl
	if decl.Name != nameA || decl.Value.Num == nil {
		t.Errorf("unexpected declaration %+v", decl)
	}
}

// TestParseStrings checks regular and empty strings.
func TestParseStrings(t *testing.T) {
	if value := firstValue(t, srcString); value.Str == nil ||
		strings.Trim(*value.Str, quoteChar) != valText {
		t.Errorf("unexpected string value %v", value.Str)
	}
	if value := firstValue(t, srcEmptyStr); value.Str == nil ||
		strings.Trim(*value.Str, quoteChar) != emptyText {
		t.Errorf("unexpected empty string value %v", value.Str)
	}
}

// TestParseArrays checks flat, empty and nested arrays.
func TestParseArrays(t *testing.T) {
	flat := firstValue(t, srcArray)
	if flat.Arr == nil || len(flat.Arr.Items) != parseThreeItems {
		t.Fatalf("unexpected flat array %+v", flat.Arr)
	}
	empty := firstValue(t, srcEmptyArray)
	if empty.Arr == nil || len(empty.Arr.Items) != parseNoItems {
		t.Errorf("unexpected empty array %+v", empty.Arr)
	}
	nested := firstValue(t, srcNested)
	if nested.Arr == nil || len(nested.Arr.Items) != parseThreeItems {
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
	ref := program.Items[parseSecond].Value.Ref
	if len(program.Items) != parseTwoItems || ref == nil || *ref != nameA {
		t.Errorf("unexpected reference %v", ref)
	}
	program = parseOrFail(t, srcRefInArray)
	item := program.Items[parseSecond].Value.Arr.Items[parseFirst]
	if item.Ref == nil || *item.Ref != nameA {
		t.Errorf("unexpected reference in array %v", item.Ref)
	}
}

// TestParseTopLevelItems checks a mix of declarations and values.
func TestParseTopLevelItems(t *testing.T) {
	program := parseOrFail(t, srcTopLevel)
	if len(program.Items) != parseSixItems {
		t.Fatalf("got %d items, want %d", len(program.Items), parseSixItems)
	}
	if program.Items[parseFirst].Decl == nil || program.Items[parseSecond].Value == nil {
		t.Errorf("unexpected kinds of items %+v", program.Items)
	}
}

// TestParseOptionalSemicolon checks the optional semicolon after a value.
func TestParseOptionalSemicolon(t *testing.T) {
	program := parseOrFail(t, srcSemicolons)
	if len(program.Items) != parseThreeItems {
		t.Errorf("got %d items, want %d", len(program.Items), parseThreeItems)
	}
}

// TestParseComments checks line and block comments.
func TestParseComments(t *testing.T) {
	sources := []string{srcLineCmt, srcBlockCmt, srcEmptyBlock}
	for _, src := range sources {
		program := parseOrFail(t, src)
		if len(program.Items) != parseTwoItems {
			t.Errorf("source %q gave %d items", src, len(program.Items))
		}
	}
}

// TestParseCommentMarksInStrings checks that comment marks inside strings
// do not start comments.
func TestParseCommentMarksInStrings(t *testing.T) {
	percent := firstValue(t, srcPercentStr)
	brace := firstValue(t, srcBraceStr)
	if strings.Trim(*percent.Str, quoteChar) != valPercent {
		t.Errorf("got %q", *percent.Str)
	}
	if strings.Trim(*brace.Str, quoteChar) != valBrace {
		t.Errorf("got %q", *brace.Str)
	}
}

// TestParseEmptyPrograms checks that empty input is a valid configuration.
func TestParseEmptyPrograms(t *testing.T) {
	for _, src := range []string{emptyText, srcOnlyCmt} {
		if program := parseOrFail(t, src); len(program.Items) != parseNoItems {
			t.Errorf("source %q gave %d items", src, len(program.Items))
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
		"unterminated string":   `"abc;`,
		"unclosed array":        "(1, 2;",
		"missing comma":         "(1 2)",
		"trailing comma":        "(1,)",
		"bad number in array":   "(1.2.3)",
		"bad exponent":          "1e+",
		"unknown symbol":        "@",
		"unclosed reference":    "#[B",
		"lowercase reference":   "#[b]",
		"bare reference":        "#B",
		"square brackets array": "[1, 2]",
		"stray semicolon":       ";",
		"double semicolon":      "1;;",
		"declaration no end":    "var A 1 2",
		"declaration no value":  "var A",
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
