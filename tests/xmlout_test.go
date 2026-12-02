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
  <number>42</number>
</config>
`

	xmlWantString = xmlHead + `<config>
  <string>hello</string>
</config>
`

	xmlWantNested = xmlHead + `<config>
  <array>
    <number>1</number>
    <array>
      <string>x</string>
      <array>
      </array>
    </array>
  </array>
</config>
`

	xmlWantTwo = xmlHead + `<config>
  <number>1</number>
  <string>two</string>
</config>
`

	xmlWantEscaped = xmlHead + `<config>
  <string>&lt;a&gt; &amp; &#34;q&#34;</string>
</config>
`

	xmlNumber1 = "1"
	xmlNumber  = "42"
	xmlText    = "hello"
	xmlTwo     = "two"
	xmlLeaf    = "x"
	xmlSpecial = `<a> & "q"`
)

// renderOrFail renders values and fails the test on error.
func renderOrFail(t *testing.T, values ...model.Value) string {
	t.Helper()
	got, err := xmlout.Render(values)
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
		input []model.Value
		want  string
	}{
		{"empty", nil, xmlWantEmpty},
		{"number", []model.Value{model.NewNumber(xmlNumber)}, xmlWantNumber},
		{"string", []model.Value{model.NewString(xmlText)}, xmlWantString},
		{"nested", []model.Value{nested}, xmlWantNested},
		{"two", []model.Value{
			model.NewNumber(xmlNumber1), model.NewString(xmlTwo),
		}, xmlWantTwo},
		{"escaped", []model.Value{model.NewString(xmlSpecial)}, xmlWantEscaped},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := renderOrFail(t, tc.input...); got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

// TestRenderWellFormed checks that the output is parseable XML.
func TestRenderWellFormed(t *testing.T) {
	nested := model.NewArray([]model.Value{model.NewString(xmlSpecial)})
	decoder := xml.NewDecoder(strings.NewReader(renderOrFail(t, nested)))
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
