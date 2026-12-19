package main

import (
	"container/ring"
	"fmt"
	"io"
	"os"
)

func newRing(values ...int) *ring.Ring {
	r := ring.New(len(values))
	p := r
	for _, value := range values {
		p.Value = value
		p = p.Next()
	}
	return r
}

// tag::ring-values[]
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
	r := newRing(1, 2, 3, 4)
	part := detach(r, 2)
	if _, err := fmt.Fprintf(w, "remaining: %v removed: %v\n",
		values(r), values(part)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "full cycle detached: %t\n",
		detach(r, r.Len()) != nil); err != nil {
		return err
	}
	old := r.Link(part)
	_, err := fmt.Fprintf(w, "joined: %v old successor: %d\n",
		values(r), old.Value)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
