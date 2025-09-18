package main

import "strings"

type StyleRule struct {
	selector string
	props    map[string]string
}

func (s *StyleRule) String() string {
	return ""
}

func Style(selector string) *StyleRule {
	return &StyleRule{
		selector: selector,
		props:    map[string]string{},
	}
}

func (s *StyleRule) Render(indent int) string {
	var (
		ind = strings.Repeat("  ", indent)
		sb  strings.Builder
	)

	sb.WriteString(ind + s.selector + " {\n")

	for k, v := range s.props {
		sb.WriteString(ind + "  " + k + ": " + v + ";\n")
	}

	sb.WriteString(ind + "}\n")

	return sb.String()
}

type StyleSheetNode struct {
	rules []*StyleRule
}

func StyleSheet(rules ...*StyleRule) *StyleSheetNode {
	return &StyleSheetNode{rules: rules}
}

func (s *StyleSheetNode) Render(indent int) string {
	var (
		ind = strings.Repeat("  ", indent)
		sb  strings.Builder
	)

	sb.WriteString(ind + "<style>\n")
	for _, r := range s.rules {
		sb.WriteString(r.Render(indent + 1))
	}

	sb.WriteString(ind + "</style>\n")

	return sb.String()
}
