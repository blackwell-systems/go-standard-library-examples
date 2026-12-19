package main

import (
	"fmt"
	"sync"
)

// tag::producer[]
func feed(stop <-chan struct{}, jobs chan<- int, values []int) {
	defer close(jobs)
	for _, n := range values {
		select {
		case <-stop:
			return
		case jobs <- n:
		}
	}
}

// end::producer[]

// tag::worker[]
func work(stop <-chan struct{}, jobs <-chan int, results chan<- int) {
	for {
		select {
		case <-stop:
			return
		case n, ok := <-jobs:
			if !ok {
				return
			}
			select {
			case <-stop:
				return
			case results <- n * n:
			}
		}
	}
}

// end::worker[]

// tag::stream[]
func stream(stop <-chan struct{}, values []int) (
	<-chan int, <-chan struct{},
) {
	jobs := make(chan int, 2)
	results := make(chan int)
	done := make(chan struct{})
	var tasks sync.WaitGroup
	tasks.Add(3)
	go func() {
		defer tasks.Done()
		feed(stop, jobs, values)
	}()
	for range 2 {
		go func() {
			defer tasks.Done()
			work(stop, jobs, results)
		}()
	}
	go func() {
		tasks.Wait()
		close(results)
		close(done)
	}()
	return results, done
}

// end::stream[]

// tag::consume[]
func takeOne(values []int) bool {
	stop := make(chan struct{})
	results, done := stream(stop, values)
	_, ok := <-results
	close(stop)
	<-done
	return ok
}

// end::consume[]

func main() {
	values := []int{2, 3, 4, 5}
	results, done := stream(nil, values)
	sum := 0
	for n := range results {
		sum += n
	}
	<-done
	fmt.Println(sum)
	fmt.Println(takeOne(values))
	fmt.Println(takeOne(nil))
}
