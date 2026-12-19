package main

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
)

// tag::types[]
type job struct {
	index int
	text  string
}

type result struct {
	index int
	value int
	err   error
}

// end::types[]

// tag::parse[]
func parse(jobs <-chan job, out chan<- result) {
	for j := range jobs {
		n, err := strconv.Atoi(j.text)
		if err != nil {
			err = fmt.Errorf("record %d: %w", j.index, err)
		}
		out <- result{index: j.index, value: n, err: err}
	}
}

// end::parse[]

// tag::collect[]
func collect(in []string) []result {
	jobs := make(chan job, 2)
	out := make(chan result)
	var workers sync.WaitGroup
	for range 2 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			parse(jobs, out)
		}()
	}
	go func() {
		defer close(jobs)
		for i, text := range in {
			jobs <- job{index: i, text: text}
		}
	}()
	go func() {
		workers.Wait()
		close(out)
	}()
	ordered := make([]result, len(in))
	for r := range out {
		ordered[r.index] = r
	}
	return ordered
}

// end::collect[]

func main() {
	for _, r := range collect([]string{"12", "bad", "7"}) {
		if r.err != nil {
			fmt.Println(r.index, errors.Is(r.err, strconv.ErrSyntax))
		} else {
			fmt.Println(r.index, r.value)
		}
	}
}
