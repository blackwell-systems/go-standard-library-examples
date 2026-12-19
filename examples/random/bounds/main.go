package main

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"time"
)

// tag::scripted[]
type scriptedSource struct {
	words []uint64
	calls int
}

func (s *scriptedSource) Uint64() uint64 {
	if s.calls == len(s.words) {
		panic("script exhausted")
	}
	x := s.words[s.calls]
	s.calls++
	return x
}

// end::scripted[]

func run(out io.Writer) error {
	// tag::generic-local[]
	type Count int16
	r := rand.New(rand.NewPCG(7, 11))
	var n Count = r.N(Count(8))
	var m uint8 = r.N[uint8](8)
	wait := r.N(10 * time.Second)
	if _, err := fmt.Fprintf(out, "%T=%d %T=%d wait=%v\n",
		n, n, m, m, wait); err != nil {
		return err
	}
	// end::generic-local[]
	// tag::bounded-rejection[]
	s := &scriptedSource{words: []uint64{0, ^uint64(0)}}
	r = rand.New(s)
	index := r.Uint64N(3)
	if _, err := fmt.Fprintf(out, "index=%d draws=%d\n",
		index, s.calls); err != nil {
		return err
	}
	// end::bounded-rejection[]
	// tag::float-grid[]
	s = &scriptedSource{words: []uint64{0, ^uint64(0)}}
	r = rand.New(s)
	_, err := fmt.Fprintf(out, "grid: %g %g\n",
		r.Float64(), r.Float64())
	// end::float-grid[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
