package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

// tag::mac[]
func tag(key, body []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(body)
	return h.Sum(nil)
}

func valid(key, body, received []byte) bool {
	return hmac.Equal(tag(key, body), received)
}

// end::mac[]

func run(w io.Writer) error {
	// tag::use[]
	key := make([]byte, 32)
	rand.Read(key)

	body := []byte("record:oak")
	mac := tag(key, body)
	fmt.Fprintln(w, "original:", valid(key, body, mac))
	fmt.Fprintln(w, "changed body:", valid(key, []byte("record:elm"), mac))
	fmt.Fprintln(w, "shortened tag:", valid(key, body, mac[:16]))
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
