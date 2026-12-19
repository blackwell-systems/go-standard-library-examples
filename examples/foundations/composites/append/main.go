package main

import "fmt"

// tag::example[]
func main() {
	a := [4]int{10, 20, 30, 40}
	s := a[:2]
	t := append(s, 99)
	fmt.Println("reuse:", a, t)
	u := append(s[:2:2], 77)
	u[0] = 11
	fmt.Println("detached:", a, u)
	fmt.Println("lengths:", len(s), len(t), len(u))
	base := make([]int, 2, 4)
	x := append(base, 1)
	y := append(base, 2)
	fmt.Println("same base:", x, y)
	var data []byte
	data = append(data, "Go"...)
	fmt.Printf("bytes: %q\n", data)
}

// end::example[]
