package main

import "fmt"

// tag::example[]
func main() {
	a := [5]int{10, 20, 30, 40, 50}
	s := a[1:3]
	t := s
	t[0] = 21
	t = t[:3]
	fmt.Println("array:", a)
	fmt.Println("s:", s, len(s), cap(s))
	fmt.Println("t:", t, len(t), cap(t))
	var absent []int
	empty := []int{}
	ready := make([]int, 2, 4)
	fmt.Println("nil:", absent == nil, len(absent), cap(absent))
	fmt.Println("empty:", empty == nil, len(empty), cap(empty))
	fmt.Println("make:", ready, len(ready), cap(ready))
}

// end::example[]
