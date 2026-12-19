package main

import (
	"fmt"
	"io"
	"os"
)

// tag::identity[]
type Scores []int
type OtherScores []int
type LegacyScores = Scores

type Stored struct {
	N int `json:"n"`
}

type Display struct {
	N int `json:"number"`
}

// end::identity[]

// tag::relations[]
func run(w io.Writer) error {
	var s Scores = []int{3, 5}
	var raw []int = s
	var alias LegacyScores = s
	other := OtherScores(s)
	raw[0] = 8
	value := Display(Stored{N: 7})
	_, err := fmt.Fprintf(w, "named: %v, alias: %v, other: %v\n"+
		"converted field: %d\n", s, alias, other, value.N)
	return err
}

// end::relations[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
