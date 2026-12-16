package main

import (
	"fmt"
	"io"
	"log"
	"strings"
)

// tag::example[]
func main() {
	r := strings.NewReader("Go library")
	data, err := io.ReadAll(r)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))
}

// end::example[]
