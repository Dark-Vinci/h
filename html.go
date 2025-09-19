package main

func HTML() *Element {
	return &Element{
		tag: "html",
	}
}

func Head() *Element {
	return &Element{
		tag: "head",
	}
}

func Body() *Element {
	return &Element{
		tag: "body",
	}
}

func Title(text string) *Element {
	return &Element{
		tag: "title",
	}
}

func Link() *Element {
	return &Element{
		tag: "link",
	}
}

func Meta() *Element {
	return &Element{
		tag: "meta",
	}
}

func Script() *Element {
	return &Element{
		tag: "script",
	}
}

func Div() *Element {
	return &Element{
		tag: "div",
	}
}

func Span() *Element {
	return &Element{
		tag: "span",
	}
}

func P(text string) *Element {
	return &Element{
		tag: "p",
	}
}

func H1(text string) *Element {
	return &Element{
		tag: "h1",
	}
}

func H2(text string) *Element {
	return &Element{
		tag: "h2",
	}
}

func H3(text string) *Element {
	return &Element{
		tag: "h3",
	}
}

func H4(text string) *Element {
	return &Element{
		tag: "h4",
	}
}

func H5(text string) *Element {
	return &Element{
		tag: "h5",
	}
}

func H6(text string) *Element {
	return &Element{
		tag: "h6",
	}
}

func Button(text string) *Element {
	return &Element{
		tag: "button",
	}
}

func Img() *Element {
	return &Element{
		tag:         "img",
		selfClosing: true,
	}
}

func Video() *Element {
	return &Element{
		tag: "video",
	}
}

func Thead() *Element {
	return &Element{
		tag: "thead",
	}
}

func Ul() *Element {
	return &Element{
		tag: "ul",
	}
}

func Ol() *Element {
	return &Element{
		tag: "ol",
	}
}

func Li() *Element {
	return &Element{
		tag: "li",
	}
}

func A() *Element {
	return &Element{
		tag: "a",
	}
}

func Area() *Element {
	return &Element{
		tag: "araa",
	}
}

func Svg() *Element {
	return &Element{
		tag: "svg",
	}
}

func Canvas() *Element {
	return &Element{
		tag: "canvas",
	}
}

func Figure() *Element {
	return &Element{
		tag: "figure",
	}
}

func Picture() *Element {
	return &Element{
		tag: "picture",
	}
}

func Nav() *Element {
	return &Element{}
}
