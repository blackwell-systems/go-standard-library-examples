package main

import (
	"fmt"
	"sync"
)

// tag::workers[]
func total(values []int) int {
	jobs := make(chan int, 2)
	results := make(chan int)
	var workers sync.WaitGroup
	for range 2 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for n := range jobs {
				results <- n * n
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, n := range values {
			jobs <- n
		}
	}()
	go func() {
		workers.Wait()
		close(results)
	}()
	sum := 0
	for n := range results {
		sum += n
	}
	return sum
}

// end::workers[]

func main() {
	fmt.Println(total([]int{2, 3, 4, 5}))
	fmt.Println(total(nil))
}
