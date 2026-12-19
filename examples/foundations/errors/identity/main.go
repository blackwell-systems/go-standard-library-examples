package main

import (
	"errors"
	"fmt"
)

// tag::example[]
var errMissing = errors.New("missing record")

func lookup() error {
	return errMissing
}

func main() {
	a := lookup()
	b := errors.New("missing record")
	fmt.Println("same text:", a.Error() == b.Error())
	fmt.Println("same identity:", a == b)
	fmt.Println("sentinel:", errors.Is(a, errMissing))
	fmt.Println("new error:", errors.Is(b, errMissing))
}

// end::example[]
