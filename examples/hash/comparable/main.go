package main

import (
	"fmt"
	"hash/maphash"
	"io"
	"math"
	"os"
)

// tag::try-hash[]
func tryHash(seed maphash.Seed, v any) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	maphash.Comparable(seed, v)
	return nil
}

// end::try-hash[]

func run(w io.Writer) error {
	// tag::comparable[]
	type reading struct {
		sensor string
		value  float64
	}
	seed := maphash.MakeSeed()
	a := reading{"door", 0}
	b := reading{"door", math.Copysign(0, -1)}
	fmt.Fprintln(w, "equal:", a == b, "same hash:",
		maphash.Comparable(seed, a) == maphash.Comparable(seed, b))
	fmt.Fprintln(w, "string:", tryHash(seed, "door"))
	fmt.Fprintln(w, "slice:", tryHash(seed, []int{1}))
	var h maphash.Hash
	maphash.WriteComparable(&h, a)
	fmt.Fprintln(w, "unseeded, a lost:",
		h.Sum64() == maphash.Bytes(h.Seed(), nil))
	h.Reset()
	maphash.WriteComparable(&h, a)
	fmt.Fprintln(w, "seeded, a lost:",
		h.Sum64() == maphash.Bytes(h.Seed(), nil))
	// end::comparable[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
