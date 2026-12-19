package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
)

// tag::sign[]
func main() {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	message := []byte("record:oak")
	sig := ed25519.Sign(priv, message)
	fmt.Println("valid:", ed25519.Verify(pub, message, sig))
	changed := []byte("record:elm")
	fmt.Println("changed:", ed25519.Verify(pub, changed, sig))
}

// end::sign[]
