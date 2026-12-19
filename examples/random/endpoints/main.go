package main

import (
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
)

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

func run(out io.Writer) error {
	// tag::endpoints[]
	script := func(words ...uint64) *rand.Rand {
		return rand.New(&scriptedSource{words: words})
	}
	fmt.Fprintln(out, "exponential:",
		script(0).ExpFloat64(),
		script(1<<32-1, 0).ExpFloat64())
	fmt.Fprintln(out, "normal:",
		script(1<<31, 0, 0).NormFloat64(),
		script(1<<31-1, 0, 0).NormFloat64())
	// end::endpoints[]
	// tag::zipf-limits[]
	r := rand.New(rand.NewPCG(7, 11))
	fmt.Fprintln(out, "nil for s=1:",
		rand.NewZipf(r, 1, 1, 3) == nil)
	fmt.Fprintln(out, "nil for s=NaN:",
		rand.NewZipf(r, math.NaN(), 1, 3) == nil)
	z := rand.NewZipf(r, math.Nextafter(1, 2), 1, 0)
	outside := false
	for range 1000 {
		if z.Uint64() > 0 {
			outside = true
		}
	}
	fmt.Fprintln(out, "rank above imax:", outside)
	// end::zipf-limits[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
