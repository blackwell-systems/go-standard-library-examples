package main

import (
	"fmt"

	"github.com/blackwell-systems/go-standard-library-examples/examples/foundations/toolchain/initialization/settings"
)

// tag::initialization[]
var title = initializeTitle()

func initializeTitle() string {
	value := settings.Label()
	fmt.Println("main variable:", value)
	return value
}

func init() {
	fmt.Println("main init")
}

func main() {
	fmt.Println("main:", title)
}

// end::initialization[]
