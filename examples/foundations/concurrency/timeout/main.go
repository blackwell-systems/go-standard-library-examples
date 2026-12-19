package main

import (
	"errors"
	"fmt"
	"time"
)

var errTimeout = errors.New("wait expired")
var errClosed = errors.New("result channel closed")

// tag::wait[]
func wait(in <-chan int, expired <-chan time.Time) (int, error) {
	select {
	case v, ok := <-in:
		if !ok {
			return 0, errClosed
		}
		return v, nil
	case <-expired:
		return 0, errTimeout
	}
}

// end::wait[]

// tag::timer[]
func within(in <-chan int, d time.Duration) (int, error) {
	timer := time.NewTimer(d)
	defer timer.Stop()
	return wait(in, timer.C)
}

// end::timer[]

func main() {
	in := make(chan int, 1)
	in <- 42
	fmt.Println(wait(in, nil))
	fmt.Println(within(nil, 0))
}
