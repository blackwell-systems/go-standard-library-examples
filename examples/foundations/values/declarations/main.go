package main

import "fmt"

// tag::example[]
func main() {
	var count int
	var ready bool
	var label string
	var next *int

	fmt.Printf("initial: %d %t %q %t\n",
		count, ready, label, next == nil)

	var capacity int = 8
	var used = 3
	remaining := capacity - used
	count = used
	ready = true
	label = "batch"

	fmt.Printf("updated: %d %t %q\n", count, ready, label)
	fmt.Printf("remaining: %d (%T)\n", remaining, remaining)
}

// end::example[]
