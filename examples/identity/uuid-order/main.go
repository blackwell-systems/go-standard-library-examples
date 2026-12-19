package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"uuid"
)

type records map[uuid.UUID]string

// tag::record-identity[]
func (r records) insert(id uuid.UUID, value string) bool {
	if _, exists := r[id]; exists {
		return false
	}
	r[id] = value
	return true
}

// end::record-identity[]

// tag::id-order[]
func orderedIDs(r records) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(r))
	for id := range r {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, uuid.UUID.Compare)
	return ids
}

// end::id-order[]

func run(w io.Writer) error {
	a := uuid.MustParse("00000000-00ff-7000-8000-000000000000")
	b := uuid.MustParse("00000000-0100-7000-8000-000000000000")
	alias := uuid.MustParse("0000000000ff70008000000000000000")
	r := make(records)
	r.insert(b, "second")
	r.insert(a, "first")
	duplicate := !r.insert(alias, "replacement")
	if _, err := fmt.Fprintf(w, "duplicate=%t count=%d\n",
		duplicate, len(r)); err != nil {
		return err
	}
	for _, id := range orderedIDs(r) {
		if _, err := fmt.Fprintf(w, "%s: %s\n", id, r[id]); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
