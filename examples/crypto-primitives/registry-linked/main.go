package main

import (
	"crypto"
	_ "crypto/sha256"
	"fmt"
)

// tag::availability[]
func main() {
	h := crypto.SHA256
	fmt.Println("digest size:", h.Size())
	fmt.Println("linked:", h.Available())
	if h.Available() {
		fmt.Println("constructed size:", h.New().Size())
	}
}

// end::availability[]
