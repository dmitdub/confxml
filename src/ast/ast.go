// Package ast contains the syntax tree of the educational configuration
// language. The struct tags form the grammar used by the participle parser.
package ast

import "github.com/alecthomas/participle/v2/lexer"

// Program is a whole configuration: a sequence of constant declarations.
type Program struct {
	Decls []*Decl `parser:"@@*"`
}

// Decl is a translation-time constant declaration: var NAME value;
type Decl struct {
	Pos   lexer.Position
	Name  string `parser:"Var @Name"`
	Value *Value `parser:"@@ \";\""`
}

// Value is a number, a string, an array or a constant reference.
type Value struct {
	Pos lexer.Position
	Num *string `parser:"  @Number"`
	Str *string `parser:"| @String"`
	Arr *Array  `parser:"| @@"`
	Ref *string `parser:"| RefOpen @Name \"]\""`
}

// Array is a parenthesised, comma separated list of values.
type Array struct {
	Items []*Value `parser:"\"(\" ( @@ ( \",\" @@ )* )? \")\""`
}
