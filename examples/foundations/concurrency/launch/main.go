package main

import "fmt"

// tag::launch[]
func calculate(n int) int {
	result := make(chan int)
	go func(x int) {
		result <- x * x
	}(n)
	return <-result
}

// end::launch[]

// tag::join[]
func completed() string {
	done := make(chan struct{})
	var message string
	go func() {
		defer close(done)
		message = "finished"
	}()
	<-done
	return message
}

// end::join[]

func main() {
	fmt.Println(calculate(7))
	fmt.Println(completed())
}
