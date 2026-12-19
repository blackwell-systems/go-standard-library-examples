package main

import "fmt"

// tag::example[]
func main() {
	count := 4
	{
		count := count + 1
		fmt.Println("inner:", count)
	}
	fmt.Println("outer:", count)
	{
		count = count + 1
	}
	fmt.Println("assigned:", count)

	count, limit := 6, 10
	fmt.Println("same block:", count, limit)
}

// end::example[]
