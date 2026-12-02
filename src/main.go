// Command confxml translates the educational configuration language
// to XML: the input is read from stdin and the result goes to stdout.
package main

import (
	"os"

	"github.com/dmitdub/confxml/src/cli"
)

// main runs the translator and exits with its status code.
func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
