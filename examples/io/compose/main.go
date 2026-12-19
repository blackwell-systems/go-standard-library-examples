package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
)

// tag::concat[]
func concat() {
	r := io.MultiReader(strings.NewReader("AB"),
		strings.NewReader(""), strings.NewReader("CD"))
	data, err := io.ReadAll(r)
	fmt.Printf("concat: %q %v\n", data, err)
}

// end::concat[]

// tag::fanout[]
func fanout() {
	var first, second bytes.Buffer
	w := io.MultiWriter(&first, &second)
	n, err := w.Write([]byte("ABCD"))
	fmt.Printf("fanout: %d %q %q %v\n",
		n, first.String(), second.String(), err)
}

// end::fanout[]

// tag::fanout-failure[]
type partialWriter struct {
	bytes.Buffer
	err error
}

func (w *partialWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	n, _ := w.Buffer.Write(p[:1])
	return n, w.err
}

func fanoutFailure() {
	var first, last bytes.Buffer
	middle := &partialWriter{err: errors.New("write failure")}
	w := io.MultiWriter(&first, middle, &last)
	n, err := w.Write([]byte("ABCD"))
	fmt.Printf("failure: %d %q %q %q %v\n",
		n, first.String(), middle.String(), last.String(), err)
}

// end::fanout-failure[]

// tag::tee[]
func tee() {
	src := strings.NewReader("ABCD")
	var seen bytes.Buffer
	r := io.TeeReader(src, &seen)
	p := make([]byte, 2)
	n, err := io.ReadFull(r, p)
	fmt.Printf("tee: %d %q seen=%q remaining=%d %v\n",
		n, p[:n], seen.String(), src.Len(), err)
}

// end::tee[]

// tag::example[]
func main() {
	concat()
	fanout()
	fanoutFailure()
	tee()
}

// end::example[]
