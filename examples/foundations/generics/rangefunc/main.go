package main

import "fmt"

// tag::producer[]
func Count(n int, finished func()) func(func(int) bool) {
	return func(yield func(int) bool) {
		defer finished()
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

// end::producer[]

func main() {
	// tag::consumer[]
	seq := Count(4, func() { fmt.Println("done") })
	for n := range seq {
		if n == 1 {
			continue
		}
		fmt.Println(n)
		if n == 2 {
			break
		}
	}
	// end::consumer[]
	// tag::callback[]
	seq(func(n int) bool {
		fmt.Println("callback", n)
		return false
	})
	// end::callback[]
}
