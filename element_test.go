package main

import "fmt"

func new_test() {
	doc := HTML().
		Child(
			Head().
				Child(Title("Styled Page")),
		).
		Style(
			*Style("").
				BgClip("green").
				BgClip(""),
		)

	fmt.Println(doc)
}
