package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unique"
)

// tag::canonical-equality[]
func canonicalEquality() (equal, distinct bool) {
	a := strings.Clone("region-west")
	b := strings.Clone("region-west")
	left := unique.Make(a)
	right := unique.Make(b)
	other := unique.Make("region-east")
	return left == right, left != other
}

// end::canonical-equality[]

type record struct {
	Name string
	Rank *int
}

// tag::shallow-handle[]
func sharedField() (name string, rank int) {
	n := 1
	h := unique.Make(record{Name: "west", Rank: &n})
	changed := h.Value()
	changed.Name = "east"
	*changed.Rank = 2
	original := h.Value()
	return original.Name, *original.Rank
}

// end::shallow-handle[]

func run(w io.Writer) error {
	equal, distinct := canonicalEquality()
	if _, err := fmt.Fprintf(w, "equal=%t distinct=%t\n",
		equal, distinct); err != nil {
		return err
	}
	name, rank := sharedField()
	_, err := fmt.Fprintf(w, "name=%s shared rank=%d\n", name, rank)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
