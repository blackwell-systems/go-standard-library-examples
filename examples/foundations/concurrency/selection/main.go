package main

import (
	"fmt"
	"slices"
)

// tag::merge[]
func merge(a, b <-chan int) []int {
	var result []int
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil
				continue
			}
			result = append(result, v)
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			result = append(result, v)
		}
	}
	return result
}

// end::merge[]

func input(values ...int) <-chan int {
	ch := make(chan int, len(values))
	for _, v := range values {
		ch <- v
	}
	close(ch)
	return ch
}

func main() {
	values := merge(input(1, 3), input(2, 4))
	slices.Sort(values)
	fmt.Println(values)
}
