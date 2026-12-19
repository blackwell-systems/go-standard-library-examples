package main

// tag::example[]
func invalid(in <-chan int, out chan<- int) {
	in <- 1
	<-out
}

// end::example[]
