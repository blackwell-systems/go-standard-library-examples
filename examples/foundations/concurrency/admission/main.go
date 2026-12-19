package main

import "fmt"

// tag::acquire[]
func tryAcquire(slots chan<- struct{}) bool {
	select {
	case slots <- struct{}{}:
		return true
	default:
		return false
	}
}

// end::acquire[]

// tag::release[]
func release(slots <-chan struct{}) {
	<-slots
}

// end::release[]

func main() {
	slots := make(chan struct{}, 2)
	fmt.Println(tryAcquire(slots), tryAcquire(slots))
	fmt.Println(tryAcquire(slots))
	release(slots)
	fmt.Println(tryAcquire(slots))
	release(slots)
	release(slots)
}
