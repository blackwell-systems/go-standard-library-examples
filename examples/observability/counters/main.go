package main

import (
	"expvar"
	"fmt"
	"io"
	"os"
	"sync"
)

func run(w io.Writer) error {
	// tag::counter-observation[]
	var completed expvar.Int
	var seconds expvar.Float
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			completed.Add(1)
			seconds.Add(0.5)
		})
	}
	wg.Wait()
	mean := seconds.Value() / float64(completed.Value())
	fmt.Fprintf(w, "completed=%d mean=%gs\n",
		completed.Value(), mean)
	// end::counter-observation[]

	// tag::function-observation[]
	queue := make(chan int, 8)
	depth := expvar.Func(func() any { return len(queue) })

	var service expvar.Map
	service.Set("completed", &completed)
	service.Set("depth", depth)
	service.Add("refused", 1)
	queue <- 1
	queue <- 2
	fmt.Fprintln(w, service.String())
	// end::function-observation[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
