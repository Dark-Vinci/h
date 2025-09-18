package main

type Node interface {
	Render(ident int) string
}

type TextNode struct {
	text string
}

type EmptyNode struct{}
