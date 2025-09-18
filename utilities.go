package main

func If(cond bool, el *Element) *Element {
	if cond {
		return el
	}

	return nil
}
