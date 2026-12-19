package main

import "fmt"

// tag::example[]
func main() {
	kind := "read"
	switch kind {
	case "read", "list":
		fmt.Println("inspect")
	case "write":
		fmt.Println("modify")
	default:
		fmt.Println("unknown")
	}

	switch n := 12; {
	case n >= 10:
		fmt.Println("large")
	case n >= 5:
		fmt.Println("medium")
	default:
		fmt.Println("small")
	}

	switch 1 {
	case 1:
		fmt.Println("first")
		fallthrough
	case 2:
		fmt.Println("next body")
	}
}

// end::example[]
