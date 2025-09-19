package main

import (
	"fmt"
	"strings"
)

type Element struct {
	tag         string
	attributes  map[string]string
	children    []Node
	selfClosing bool
}

func newElements(tag string) *Element {
	return &Element{
		tag:        tag,
		attributes: make(map[string]string),
	}
}

func (e *Element) Class(value string) *Element {
	if _, ok := e.attributes["class"]; !ok {
		e.attributes["class"] = value
	} else {
		e.attributes["class"] = fmt.Sprintf("%s, %s", value, e.attributes["class"])
	}

	return e
}

func (e *Element) ID(value string) *Element {
	e.attributes["id"] = value

	return e
}

func (e *Element) Child(value Node) *Element {
	e.children = append(e.children, value)

	return e
}

func (e *Element) Style(style StyleRule) *Element {
	e.attributes["style"] = style.String()
	return e
}

func (e *Element) StyleIf(condition bool, style StyleRule) *Element {
	if !condition {
		return e
	}

	e.attributes["style"] = fmt.Sprintf("%s \n %s", e.attributes["style"], style.String())

	return e
}

func (e *Element) Children(value []Node) *Element {
	e.children = append(e.children, value...)
	return e
}

func (e *Element) ChildrenIf(condition bool, value []Node) *Element {
	if !condition {
		return e
	}

	e.children = append(e.children, value...)
	return e
}

func (e *Element) TextIf(condition bool, value string) *Element {
	if !condition {
		return e
	}

	e.attributes["text"] = value
	return e
}

func (e *Element) ChildIf(condition bool, value Node) *Element {
	if !condition {
		return e
	}

	e.Child(value)

	return e
}

func (e *Element) Render(indent int) string {
	var (
		sb  strings.Builder
		ind = strings.Repeat("  ", indent)
	)

	sb.WriteString(ind + "<" + e.tag)

	for k, v := range e.attributes {
		sb.WriteString(" " + k + "=\"" + v + "\"")
	}

	sb.WriteString(">")

	if len(e.children) > 0 {
		sb.WriteString("\n")

		for _, c := range e.children {
			sb.WriteString(c.Render(indent + 1))
		}

		sb.WriteString(ind + "</" + e.tag + ">\n")
	} else {
		sb.WriteString("</" + e.tag + ">\n")
	}

	return sb.String()
}
