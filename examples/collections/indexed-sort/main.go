package main

import (
	"fmt"
	"io"
	"os"
	"sort"
)

// tag::indexed[]
// events describes each event by one position in both slices.
type events struct {
	seconds []int
	names   []string
}

func (e events) Len() int { return len(e.seconds) }

func (e events) Less(i, j int) bool {
	return e.seconds[i] < e.seconds[j]
}

func (e events) Swap(i, j int) {
	e.seconds[i], e.seconds[j] = e.seconds[j], e.seconds[i]
	e.names[i], e.names[j] = e.names[j], e.names[i]
}

// end::indexed[]

func run(w io.Writer) error {
	// tag::indexed-use[]
	e := events{
		seconds: []int{30, 10, 30},
		names:   []string{"stop", "start", "report"},
	}
	sort.Stable(e)
	fmt.Fprintln(w, "ascending: ", e.seconds, e.names)
	sort.Stable(sort.Reverse(e))
	fmt.Fprintln(w, "descending:", e.seconds, e.names)
	// end::indexed-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
