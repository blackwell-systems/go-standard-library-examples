package main

import "fmt"

// tag::reverse[]
func acknowledged() int {
	ch := make(chan struct{})
	var state int
	go func() {
		state = 7
		<-ch
	}()
	ch <- struct{}{}
	return state
}

// end::reverse[]

// tag::buffer[]
func queued() int {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	select {
	case ch <- 3:
		panic("third send should not proceed")
	default:
	}
	first := <-ch
	ch <- 3
	return first
}

// end::buffer[]

func main() {
	fmt.Println(acknowledged())
	fmt.Println(queued())
}
