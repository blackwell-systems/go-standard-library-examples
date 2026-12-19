// tag::example[]
package main

import (
	"fmt"
	"strings"
)

func main() {
	before, after, found := strings.Cut("name=Go", "=")
	fmt.Printf("%q %q %t\n", before, after, found)
}

// end::example[]
