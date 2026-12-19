package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
)

// tag::mac[]
func tag(key, body []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(body)
	return h.Sum(nil)
}

func valid(key, body, received []byte) bool {
	return len(received) == sha256.Size &&
		hmac.Equal(tag(key, body), received)
}

// end::mac[]

func main() {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	body := []byte("record:oak")
	mac := tag(key, body)
	fmt.Println("valid:", valid(key, body, mac))
	fmt.Println("changed:", valid(key, []byte("record:elm"), mac))
	fmt.Println("short:", valid(key, body, mac[:16]))
}
