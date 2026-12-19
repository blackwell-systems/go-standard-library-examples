package main

import (
	"fmt"
	"strconv"
	"sync"
)

// tag::results[]
type result struct {
	value int
	err   error
}

// end::results[]

// tag::modern[]
func parseAll(inputs []string) []result {
	out := make([]result, len(inputs))
	var wg sync.WaitGroup
	for i, input := range inputs {
		wg.Go(func() {
			n, err := strconv.Atoi(input)
			out[i] = result{n, err}
		})
	}
	wg.Wait()
	return out
}

// end::modern[]

// tag::explicit[]
func parseExplicit(inputs []string) []result {
	out := make([]result, len(inputs))
	var wg sync.WaitGroup
	for i, input := range inputs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := strconv.Atoi(input)
			out[i] = result{n, err}
		}()
	}
	wg.Wait()
	return out
}

// end::explicit[]

func main() {
	for _, r := range parseAll([]string{"12", "bad", "7"}) {
		fmt.Println(r.value, r.err == nil)
	}
}
