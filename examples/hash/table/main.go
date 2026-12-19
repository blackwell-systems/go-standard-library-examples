package main

import (
	"fmt"
	"hash/maphash"
	"io"
	"os"
	"slices"
)

// tag::table[]
type table struct {
	seed    maphash.Seed
	buckets [][]string
}

func newTable(buckets int) *table {
	return &table{maphash.MakeSeed(), make([][]string, buckets)}
}

func (t *table) bucket(key string) *[]string {
	h := maphash.String(t.seed, key)
	return &t.buckets[h%uint64(len(t.buckets))]
}

func (t *table) add(key string) {
	if b := t.bucket(key); !slices.Contains(*b, key) {
		*b = append(*b, key)
	}
}

func (t *table) contains(key string) bool {
	return slices.Contains(*t.bucket(key), key)
}

// end::table[]

func run(w io.Writer) error {
	// tag::use[]
	for _, buckets := range []int{64, 1} {
		t := newTable(buckets)
		t.add("first")
		t.add("second")
		fmt.Fprintf(w, "buckets=%d second=%t third=%t\n", buckets,
			t.contains("second"), t.contains("third"))
	}
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
