package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"weak"
)

type pair struct {
	First  int
	Second int
}

// tag::weak-acquire[]
func acquire(p weak.Pointer[int]) (int, bool) {
	if live := p.Value(); live != nil {
		return *live, true
	}
	return 0, false
}

// end::weak-acquire[]

// tag::weak-identity[]
func compareFields() (same, different bool, value int, ok bool) {
	p := &pair{First: 17, Second: 23}
	a := weak.Make(&p.First)
	b := weak.Make(&p.First)
	c := weak.Make(&p.Second)
	value, ok = acquire(a)
	runtime.KeepAlive(p)
	return a == b, a != c, value, ok
}

// end::weak-identity[]

func run(w io.Writer) error {
	var zero weak.Pointer[int]
	nilPointer := weak.Make((*int)(nil))
	if _, err := fmt.Fprintf(w, "zero=nil: %t absent=%t\n",
		zero == nilPointer, zero.Value() == nil); err != nil {
		return err
	}
	same, different, value, ok := compareFields()
	_, err := fmt.Fprintf(w, "same=%t different=%t value=%d ok=%t\n",
		same, different, value, ok)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
