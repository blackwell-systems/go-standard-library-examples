package main

import (
	"fmt"
	"io"
	"os"
	"runtime/metrics"
)

// tag::metric-discovery[]
func find(name string) (metrics.Description, bool) {
	for _, d := range metrics.All() {
		if d.Name == name {
			return d, true
		}
	}
	return metrics.Description{}, false
}

// end::metric-discovery[]

var sink []byte

func run(w io.Writer) error {
	// tag::metric-read[]
	const allocated = "/gc/heap/allocs:bytes"
	d, ok := find(allocated)
	fmt.Fprintf(w, "supported=%t cumulative=%t\n", ok, d.Cumulative)

	samples := []metrics.Sample{
		{Name: allocated},
		{Name: "/gc/heap/no-such-metric:bytes"},
	}
	metrics.Read(samples)
	for _, s := range samples {
		switch s.Value.Kind() {
		case metrics.KindUint64:
			fmt.Fprintln(w, s.Name, "holds a uint64")
		case metrics.KindBad:
			fmt.Fprintln(w, s.Name, "is unknown")
		}
	}

	before := samples[0].Value.Uint64()
	sink = make([]byte, 1<<20)
	metrics.Read(samples)
	change := samples[0].Value.Uint64() - before
	fmt.Fprintln(w, "at least 1 MiB more:", change >= 1<<20)
	// end::metric-read[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
