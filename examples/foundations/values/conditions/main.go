package main

import "fmt"

// tag::condition[]
func quotientWithin(total, size int) bool {
	return size > 0 && total/size <= 4
}

func main() {
	fmt.Println("zero size:", quotientWithin(12, 0))
	fmt.Println("size 3:", quotientWithin(12, 3))
	fmt.Println("size 2:", quotientWithin(12, 2))
	if n := 3 * 4; n < 10 {
		fmt.Println("small:", n)
	} else if n == 12 {
		fmt.Println("exact:", n)
	} else {
		fmt.Println("large:", n)
	}
	fmt.Println("grouping:", 2+3*4, (2+3)*4)
}

// end::condition[]
