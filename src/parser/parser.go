// Package parser turns the text of the educational configuration language
// into a syntax tree using the participle parsing library.
package parser

import (
	"fmt"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"

	"github.com/dmitdub/confxml/src/ast"
)

const (
	tokenLineComment  = "LineComment"
	tokenBlockComment = "BlockComment"
	tokenSpace        = "Space"
	tokenNumber       = "Number"
	tokenString       = "String"
	tokenVar          = "Var"
	tokenName         = "Name"
	tokenRefOpen      = "RefOpen"
	tokenPunct        = "Punct"
)

const (
	patternLineComment  = `%[^\n]*`
	patternBlockComment = `\{[^}]*\}`
	patternSpace        = `\s+`
	patternNumber       = `-?(\d+\.\d*|\.\d+|\d+)([eE][-+]?\d+)?`
	patternString       = `"[^"]*"`
	patternVar          = `var\b`
	patternName         = `[A-Z]+`
	patternRefOpen      = `#\[`
	patternPunct        = `[(),;\]]`
)

// rules lists the lexer rules; earlier rules win on the same position.
var rules = []lexer.SimpleRule{
	{Name: tokenLineComment, Pattern: patternLineComment},
	{Name: tokenBlockComment, Pattern: patternBlockComment},
	{Name: tokenSpace, Pattern: patternSpace},
	{Name: tokenNumber, Pattern: patternNumber},
	{Name: tokenString, Pattern: patternString},
	{Name: tokenVar, Pattern: patternVar},
	{Name: tokenName, Pattern: patternName},
	{Name: tokenRefOpen, Pattern: patternRefOpen},
	{Name: tokenPunct, Pattern: patternPunct},
}

// grammar is the parser built from the struct tags of the ast package.
var grammar = participle.MustBuild[ast.Program](
	participle.Lexer(lexer.MustSimple(rules)),
	participle.Elide(tokenLineComment, tokenBlockComment, tokenSpace),
)

// Parse parses the configuration text and reports syntax errors with
// their line and column.
func Parse(text string) (*ast.Program, error) {
	program, err := grammar.ParseString("", text)
	if err != nil {
		return nil, fmt.Errorf("syntax error: %w", err)
	}
	return program, nil
}
