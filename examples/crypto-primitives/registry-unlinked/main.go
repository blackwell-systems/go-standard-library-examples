package main

import (
	"crypto"
	"fmt"
)

// tag::availability[]
func main() {
	h := crypto.SHA256
	fmt.Println("digest size:", h.Size())
	fmt.Println("linked:", h.Available())
}

// end::availability[]
