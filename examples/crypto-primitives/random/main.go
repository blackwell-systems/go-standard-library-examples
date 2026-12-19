package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// tag::random[]
func main() {
	secret := make([]byte, 32)
	n, err := rand.Read(secret)
	fmt.Println("full read:", n == len(secret) && err == nil)
	v, err := rand.Int(rand.Reader, big.NewInt(17))
	fmt.Println("in range:", err == nil &&
		v.Sign() >= 0 && v.Cmp(big.NewInt(17)) < 0)
}

// end::random[]
