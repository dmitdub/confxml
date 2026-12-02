// Package cli implements the command line interface of the translator.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/dmitdub/confxml/src/eval"
	"github.com/dmitdub/confxml/src/parser"
	"github.com/dmitdub/confxml/src/xmlout"
)

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
	noArgs      = 0
	programName = "confxml"
	usageText   = "usage: confxml < input.cfg > output.xml\n"
)

// Run reads a configuration from stdin, writes XML to stdout and returns
// the process exit code. Diagnostics go to stderr.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(programName, flag.ContinueOnError)
	flags.SetOutput(stderr)
	if err := flags.Parse(args); err != nil {
		return parseFailureCode(err)
	}
	if flags.NArg() != noArgs {
		fmt.Fprint(stderr, usageText)
		return exitUsage
	}
	return translate(stdin, stdout, stderr)
}

// parseFailureCode maps a flag parsing error to an exit code.
func parseFailureCode(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	return exitUsage
}

// translate performs the conversion and reports errors to stderr.
func translate(stdin io.Reader, stdout, stderr io.Writer) int {
	text, err := io.ReadAll(stdin)
	if err != nil {
		return report(stderr, err)
	}
	xmlText, err := ConvertText(string(text))
	if err != nil {
		return report(stderr, err)
	}
	if _, err := io.WriteString(stdout, xmlText); err != nil {
		return report(stderr, err)
	}
	return exitOK
}

// report prints an error message and returns the failure exit code.
func report(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "%s: %v\n", programName, err)
	return exitFailure
}

// ConvertText translates configuration text to an XML document.
func ConvertText(text string) (string, error) {
	program, err := parser.Parse(text)
	if err != nil {
		return "", err
	}
	constants, err := eval.Evaluate(program)
	if err != nil {
		return "", err
	}
	return xmlout.Render(constants)
}
