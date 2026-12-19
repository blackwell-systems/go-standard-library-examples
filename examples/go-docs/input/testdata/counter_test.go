package counter_test

import (
	"fmt"

	"example.test/counter"
)

func ExampleMissing() { fmt.Println("no such name") }

func ExampleCounter_Value_small() {
	fmt.Println(counter.New(1).Value())
	// Output: 2
}

func ExampleCounter() {
	counter.New(0)
	// Output:
}

// The two sizes fit most uses.
func Example() {
	fmt.Println(counter.Small)
	fmt.Println(counter.Large)
	// Unordered output: 1000
	// 10
}
