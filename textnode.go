package main

import "strings"

func (t *TextNode) Render(indent int) string {
	ind := strings.Repeat("  ", indent)

	return ind + t.text + "\n"
}

func (EmptyNode) Render(int) string { return "" }
