package main

import "fmt"

// tag::drain[]
func produce(out chan<- int) {
	defer close(out)
	out <- 0
	out <- 8
}

func drain(in <-chan int) []int {
	var values []int
	for v := range in {
		values = append(values, v)
	}
	return values
}

// end::drain[]

// tag::closed[]
func buffered() (int, bool, int, bool) {
	ch := make(chan int, 1)
	ch <- 0
	close(ch)
	a, okA := <-ch
	b, okB := <-ch
	return a, okA, b, okB
}

// end::closed[]

func main() {
	ch := make(chan int)
	go produce(ch)
	fmt.Println(drain(ch))
	fmt.Println(buffered())
}
