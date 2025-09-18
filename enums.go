package main

type Display int

const (
	_ Display = iota
	Grid
	Flex
	Table
)

func (s Display) String() string {
	return [...]string{"", "grid", "flex", "table"}[s]
}
