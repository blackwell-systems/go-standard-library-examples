package main

import "fmt"

// tag::types[]
type Seconds int64
type Milliseconds int64
type Delay = Milliseconds

func toMilliseconds(s Seconds) Milliseconds {
	return Milliseconds(s) * 1000
}

// end::types[]

// tag::example[]
func main() {
	var seconds Seconds = 3
	var delay Delay = toMilliseconds(seconds)
	var ms Milliseconds = delay
	fmt.Printf("seconds: %d (%T)\n", seconds, seconds)
	fmt.Printf("delay: %d (%T)\n", delay, delay)
	fmt.Printf("same type: %d\n", ms)
}

// end::example[]
