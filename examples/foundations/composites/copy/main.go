package main

import "fmt"

// tag::remove[]
func removeAt(s []int, i int) []int {
	copy(s[i:], s[i+1:])
	clear(s[len(s)-1:])
	return s[:len(s)-1]
}

// end::remove[]

// tag::example[]
func main() {
	s := []int{10, 20, 30, 40}
	clone := make([]int, len(s))
	n := copy(clone, s)
	clone[0] = 99
	fmt.Println("copied:", n, s, clone)
	short := make([]int, 2)
	fmt.Println("short count:", copy(short, s), short)
	view := removeAt(s, 1)
	fmt.Println("removed:", view, "old view:", s)
	clear(view)
	fmt.Println("cleared:", s, "length:", len(view))
}

// end::example[]
