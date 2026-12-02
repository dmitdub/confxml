// Package xmlout renders evaluated values as an XML document.
package xmlout

import (
	"bytes"
	"encoding/xml"
	"strings"

	"github.com/dmitdub/confxml/src/model"
)

const (
	xmlHeader  = `<?xml version="1.0" encoding="UTF-8"?>`
	indentUnit = "  "
	rootTag    = "config"
	numberTag  = "number"
	stringTag  = "string"
	arrayTag   = "array"
)

// writer accumulates indented XML text.
type writer struct {
	buf   bytes.Buffer
	depth int
}

// Render converts the top-level values to an XML document: every value
// becomes a child of the <config> element. The text ends with a newline.
func Render(values []model.Value) (string, error) {
	w := &writer{}
	w.buf.WriteString(xmlHeader + "\n")
	w.open(rootTag)
	for _, value := range values {
		if err := w.value(value); err != nil {
			return "", err
		}
	}
	w.closeTag(rootTag)
	return w.buf.String(), nil
}

// indent writes the indentation of the current depth.
func (w *writer) indent() {
	w.buf.WriteString(strings.Repeat(indentUnit, w.depth))
}

// open writes an opening tag and increases the depth.
func (w *writer) open(tag string) {
	w.indent()
	w.buf.WriteString("<" + tag + ">\n")
	w.depth++
}

// closeTag decreases the depth and writes a closing tag.
func (w *writer) closeTag(tag string) {
	w.depth--
	w.indent()
	w.buf.WriteString("</" + tag + ">\n")
}

// value writes a value as a number, string or array element.
func (w *writer) value(value model.Value) error {
	switch value.Kind {
	case model.KindNumber:
		return w.leaf(numberTag, value.Text)
	case model.KindString:
		return w.leaf(stringTag, value.Text)
	}
	return w.array(value.Items)
}

// array writes an <array> element with nested values.
func (w *writer) array(items []model.Value) error {
	w.open(arrayTag)
	for _, item := range items {
		if err := w.value(item); err != nil {
			return err
		}
	}
	w.closeTag(arrayTag)
	return nil
}

// leaf writes an element that contains only escaped text.
func (w *writer) leaf(tag, text string) error {
	w.indent()
	w.buf.WriteString("<" + tag + ">")
	if err := xml.EscapeText(&w.buf, []byte(text)); err != nil {
		return err
	}
	w.buf.WriteString("</" + tag + ">\n")
	return nil
}
