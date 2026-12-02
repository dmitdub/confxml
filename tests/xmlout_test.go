package tests

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/dmitdub/confxml/src/model"
	"github.com/dmitdub/confxml/src/xmlout"
)

const (
	xmlHead = `<?xml version="1.0" encoding="UTF-8"?>` + "\n"

	xmlWantEmpty = xmlHead + "<config>\n</config>\n"

	xmlWantNumber = xmlHead + `<config>
  <constant name="A">
    <number>42</number>
  </constant>
</config>
`

	xmlWantString = xmlHead + `<config>
  <constant name="S">
    <string>hello</string>
  </constant>
</config>
`

	xmlWantNested = xmlHead + `<config>
  <constant name="N">
    <array>
      <number>1</number>
      <array>
        <string>x</string>
        <array>
        </array>
      </array>
    </array>
  </constant>
</config>
`

	xmlWantTwo = xmlHead + `<config>
  <constant name="A">
    <number>1</number>
  </constant>
  <constant name="B">
    <string>two</string>
  </constant>
</config>
`

	xmlWantEscaped = xmlHead + `<config>
  <constant name="E">
    <string>&lt;a&gt; &amp; &#34;q&#34;</string>
  </constant>
</config>
`

	xmlNameA   = "A"
	xmlNameB   = "B"
	xmlNameN   = "N"
	xmlNameS   = "S"
	xmlNameE   = "E"
	xmlNumber1 = "1"
	xmlNumber  = "42"
	xmlText    = "hello"
	xmlTwo     = "two"
	xmlLeaf    = "x"
	xmlSpecial = `<a> & "q"`
)

// single wraps one value into a list with one constant.
func single(name string, value model.Value) []model.Constant {
	return []model.Constant{{Name: name, Value: value}}
}

// renderOrFail renders constants and fails the test on error.
func renderOrFail(t *testing.T, constants []model.Constant) string {
	t.Helper()
	got, err := xmlout.Render(constants)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	return got
}

// TestRenderTable checks exact output for each kind of value.
func TestRenderTable(t *testing.T) {
	nested := model.NewArray([]model.Value{
		model.NewNumber(xmlNumber1),
		model.NewArray([]model.Value{
			model.NewString(xmlLeaf),
			model.NewArray(nil),
		}),
	})
	cases := []struct {
		name  string
		input []model.Constant
		want  string
	}{
		{"empty", nil, xmlWantEmpty},
		{"number", single(xmlNameA, model.NewNumber(xmlNumber)), xmlWantNumber},
		{"string", single(xmlNameS, model.NewString(xmlText)), xmlWantString},
		{"nested", single(xmlNameN, nested), xmlWantNested},
		{"two", []model.Constant{
			{Name: xmlNameA, Value: model.NewNumber(xmlNumber1)},
			{Name: xmlNameB, Value: model.NewString(xmlTwo)},
		}, xmlWantTwo},
		{"escaped", single(xmlNameE, model.NewString(xmlSpecial)), xmlWantEscaped},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := renderOrFail(t, tc.input); got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

// TestRenderWellFormed checks that the output is parseable XML.
func TestRenderWellFormed(t *testing.T) {
	nested := model.NewArray([]model.Value{model.NewString(xmlSpecial)})
	got := renderOrFail(t, single(xmlNameN, nested))
	decoder := xml.NewDecoder(strings.NewReader(got))
	for {
		_, err := decoder.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("output is not well-formed: %v", err)
		}
	}
}
