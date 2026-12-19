package main

import (
	"container/ring"
	"fmt"
	"io"
	"os"
)

// tag::ring-values[]
func newRing(values ...int) *ring.Ring {
	r := ring.New(len(values))
	p := r
	for _, value := range values {
		p.Value = value
		p = p.Next()
	}
	return r
}

func values(r *ring.Ring) []int {
	var result []int
	r.Do(func(value any) {
		result = append(result, value.(int))
	})
	return result
}

// end::ring-values[]

// tag::detach[]
// detach returns nil if no elements would be removed.
func detach(r *ring.Ring, n int) *ring.Ring {
	if r == nil || n <= 0 {
		return nil
	}
	count := n % r.Len()
	if count == 0 {
		return nil
	}
	return r.Unlink(count)
}

// end::detach[]

func run(w io.Writer) error {
	// tag::splice[]
	r := newRing(1, 2, 3, 4)
	fmt.Fprintf(w, "from 1: %v from 3: %v\n",
		values(r), values(r.Move(2)))

	removed := r.Link(r.Move(3))
	fmt.Fprintf(w, "split: %v and %v\n", values(r), values(removed))
	old := r.Link(removed)
	fmt.Fprintf(w, "joined: %v returned: %v\n", values(r), old.Value)
	// end::splice[]

	// tag::detach-use[]
	same := r.Unlink(4)
	fmt.Fprintf(w, "Unlink(4): ring %v result %v\n",
		values(r), values(same))
	fmt.Fprintf(w, "detach 4: %v\n", values(detach(r, 4)))
	part := detach(r, 2)
	fmt.Fprintf(w, "detach 2: %v leaves %v\n", values(part), values(r))
	// end::detach-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
