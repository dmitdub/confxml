package tests

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/dmitdub/confxml/src/cli"
)

const (
	cliExitOK      = 0
	cliExitFailure = 1
	cliExitUsage   = 2

	cliProgram       = "confxml"
	cliEmptyConfig   = "<config>\n</config>\n"
	cliWebserverCfg  = "../examples/webserver.cfg"
	cliWebserverXML  = "../examples/webserver.xml"
	cliExperimentCfg = "../examples/experiment.cfg"
	cliExperimentXML = "../examples/experiment.xml"

	cliAllConstructs = `% every construct of the language
{ block
  comment }
var N -2.5e1;
var S "str";
var L (#[N], #[S], (1, ()), "x");
var COPY #[L];
`

	cliAllConstructsWant = `<?xml version="1.0" encoding="UTF-8"?>
<config>
  <constant name="N">
    <number>-2.5e1</number>
  </constant>
  <constant name="S">
    <string>str</string>
  </constant>
  <constant name="L">
    <array>
      <number>-2.5e1</number>
      <string>str</string>
      <array>
        <number>1</number>
        <array>
        </array>
      </array>
      <string>x</string>
    </array>
  </constant>
  <constant name="COPY">
    <array>
      <number>-2.5e1</number>
      <string>str</string>
      <array>
        <number>1</number>
        <array>
        </array>
      </array>
      <string>x</string>
    </array>
  </constant>
</config>
`

	cliBrokenSyntax    = "var A 1"
	cliBrokenSemantics = "var A #[B];"
	cliSyntaxMessage   = "syntax error"
	cliUndefinedText   = `undefined constant "B"`
	cliUnknownFlag     = "-unknown"
	cliHelpFlag        = "-h"
	cliExtraArgument   = "file.cfg"
)

// runCli runs the command line interface with the given input.
func runCli(args []string, input string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := cli.Run(args, strings.NewReader(input), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// TestConvertTextAllConstructs checks nested constructs end to end.
func TestConvertTextAllConstructs(t *testing.T) {
	got, err := cli.ConvertText(cliAllConstructs)
	if err != nil {
		t.Fatalf("conversion failed: %v", err)
	}
	if got != cliAllConstructsWant {
		t.Errorf("got:\n%s\nwant:\n%s", got, cliAllConstructsWant)
	}
}

// TestConvertTextEmpty checks that an empty configuration is converted.
func TestConvertTextEmpty(t *testing.T) {
	got, err := cli.ConvertText("")
	if err != nil {
		t.Fatalf("conversion failed: %v", err)
	}
	if !strings.HasSuffix(got, cliEmptyConfig) {
		t.Errorf("unexpected output %q", got)
	}
}

// TestConvertTextErrors checks syntax and semantic diagnostics.
func TestConvertTextErrors(t *testing.T) {
	if _, err := cli.ConvertText(cliBrokenSyntax); err == nil ||
		!strings.Contains(err.Error(), cliSyntaxMessage) {
		t.Errorf("syntax error expected, got %v", err)
	}
	if _, err := cli.ConvertText(cliBrokenSemantics); err == nil ||
		!strings.Contains(err.Error(), cliUndefinedText) {
		t.Errorf("undefined constant expected, got %v", err)
	}
}

// TestRunSuccess checks the exit code and the output stream.
func TestRunSuccess(t *testing.T) {
	code, stdout, stderr := runCli(nil, cliAllConstructs)
	if code != cliExitOK || stdout != cliAllConstructsWant || stderr != "" {
		t.Errorf("code %d, stderr %q, stdout %q", code, stderr, stdout)
	}
}

// TestRunFailure checks that errors go to stderr with a failure code.
func TestRunFailure(t *testing.T) {
	code, stdout, stderr := runCli(nil, cliBrokenSyntax)
	if code != cliExitFailure || stdout != "" {
		t.Errorf("code %d, stdout %q", code, stdout)
	}
	if !strings.HasPrefix(stderr, cliProgram) {
		t.Errorf("unexpected stderr %q", stderr)
	}
}

// TestRunUsage checks wrong arguments and the help flag.
func TestRunUsage(t *testing.T) {
	cases := []struct {
		args []string
		want int
	}{
		{[]string{cliUnknownFlag}, cliExitUsage},
		{[]string{cliExtraArgument}, cliExitUsage},
		{[]string{cliHelpFlag}, cliExitOK},
	}
	for _, tc := range cases {
		if code, _, _ := runCli(tc.args, ""); code != tc.want {
			t.Errorf("args %v: got code %d, want %d", tc.args, code, tc.want)
		}
	}
}

// readFile returns the content of a file or fails the test.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read %s: %v", path, err)
	}
	return string(data)
}

// TestExamples checks the bundled examples against their expected XML.
func TestExamples(t *testing.T) {
	pairs := [][2]string{
		{cliWebserverCfg, cliWebserverXML},
		{cliExperimentCfg, cliExperimentXML},
	}
	for _, pair := range pairs {
		got, err := cli.ConvertText(readFile(t, pair[0]))
		if err != nil {
			t.Fatalf("%s: %v", pair[0], err)
		}
		if want := readFile(t, pair[1]); got != want {
			t.Errorf("%s:\ngot:\n%s\nwant:\n%s", pair[0], got, want)
		}
	}
}
