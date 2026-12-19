package main

import "sync"

// tag::example[]
func main() {
	var state int
	start := make(chan struct{})
	var tasks sync.WaitGroup
	tasks.Add(2)
	for i := range 2 {
		go func(v int) {
			defer tasks.Done()
			<-start
			state = v
		}(i + 1)
	}
	close(start)
	tasks.Wait()
	println(state)
}

// end::example[]
