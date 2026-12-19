package main

// tag::example[]
func main() {
	ch := make(chan int)
	ch <- 1
	<-ch
}

// end::example[]
