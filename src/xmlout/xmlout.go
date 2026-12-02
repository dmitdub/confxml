// Package xmlout renders evaluated constants as an XML document.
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
	constTag   = "constant"
	nameAttr   = "name"
	numberTag  = "number"
	stringTag  = "string"
	arrayTag   = "array"
)

// writer accumulates indented XML text.
type writer struct {
	buf   bytes.Buffer
	depth int
}

// Render converts the constants to an XML document ending with a newline.
func Render(constants []model.Constant) (string, error) {
	w := &writer{}
	w.buf.WriteString(xmlHeader + "\n")
	w.open(rootTag)
	for _, constant := range constants {
		if err := w.constant(constant); err != nil {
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

// escaped writes text with XML special characters escaped.
func (w *writer) escaped(text string) error {
	return xml.EscapeText(&w.buf, []byte(text))
}

// constant writes one <constant name="..."> element with its value.
func (w *writer) constant(constant model.Constant) error {
	w.indent()
	w.buf.WriteString("<" + constTag + " " + nameAttr + `="`)
	if err := w.escaped(constant.Name); err != nil {
		return err
	}
	w.buf.WriteString("\">\n")
	w.depth++
	if err := w.value(constant.Value); err != nil {
		return err
	}
	w.closeTag(constTag)
	return nil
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

// leaf writes an element that contains only text.
func (w *writer) leaf(tag, text string) error {
	w.indent()
	w.buf.WriteString("<" + tag + ">")
	if err := w.escaped(text); err != nil {
		return err
	}
	w.buf.WriteString("</" + tag + ">\n")
	return nil
}
