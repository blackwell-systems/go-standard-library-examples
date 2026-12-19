package main

import "fmt"

// tag::stage[]
func squares(stop <-chan struct{}, values []int) (
	<-chan int, <-chan struct{},
) {
	out := make(chan int)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer close(out)
		for _, v := range values {
			select {
			case <-stop:
				return
			case out <- v * v:
			}
		}
	}()
	return out, done
}

// end::stage[]

// tag::early[]
func first(values []int) (int, bool) {
	stop := make(chan struct{})
	out, done := squares(stop, values)
	v, ok := <-out
	close(stop)
	<-done
	return v, ok
}

// end::early[]

func main() {
	fmt.Println(first([]int{2, 3, 4}))
	fmt.Println(first(nil))
}
