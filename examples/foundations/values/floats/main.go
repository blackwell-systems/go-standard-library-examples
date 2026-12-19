package main

import (
	"fmt"
	"math"
)

// tag::precision[]
func precision() {
	var n uint32 = 1<<24 + 1
	fmt.Printf("float32: %.0f\n", float32(n))
	fmt.Printf("float64: %.0f\n", float64(n))
	var a, b float64 = 0.1, 0.2
	fmt.Println("constant sum:", 0.1+0.2 == 0.3)
	fmt.Println("runtime sum:", a+b, a+b == 0.3)
	var fraction = -3.75
	fmt.Println("truncate:", int(fraction))
}

// end::precision[]

// tag::bounds[]
func bounds() {
	var requested int = 120
	fmt.Println("bounded:", min(max(requested, 0), 100))
	nan := math.NaN()
	fmt.Println("NaN equals itself:", nan == nan)
	fmt.Println("NaN propagates:", math.IsNaN(min(1, nan)))
	zero := math.Copysign(0, -1)
	fmt.Println("min sign:", math.Signbit(min(zero, 0.0)))
	fmt.Println("max sign:", math.Signbit(max(zero, 0.0)))
}

// end::bounds[]

func main() {
	precision()
	bounds()
}
