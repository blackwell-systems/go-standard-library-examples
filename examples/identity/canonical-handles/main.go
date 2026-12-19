package main

import (
	"fmt"
	"io"
	"math"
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

// tag::unusual-values[]
func unusualValues(w io.Writer) {
	nan := unique.Make(math.NaN())
	again := unique.Make(math.NaN())
	copied := nan
	fmt.Fprintf(w, "two NaN handles equal: %t\n", nan == again)
	fmt.Fprintf(w, "copy of one handle equal: %t\n", nan == copied)

	zero := unique.Make(0.0)
	negative := unique.Make(math.Copysign(0, -1))
	fmt.Fprintf(w, "+0 and -0 equal: %t\n", zero == negative)

	small, wide := unique.Make[any](1), unique.Make[any](int64(1))
	fmt.Fprintf(w, "int 1 and int64 1 equal: %t\n", small == wide)
}

// end::unusual-values[]

func run(w io.Writer) error {
	equal, distinct := canonicalEquality()
	if _, err := fmt.Fprintf(w, "equal=%t distinct=%t\n",
		equal, distinct); err != nil {
		return err
	}
	name, rank := sharedField()
	fmt.Fprintf(w, "name=%s shared rank=%d\n", name, rank)
	unusualValues(w)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
