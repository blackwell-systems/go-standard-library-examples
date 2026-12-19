package main

import (
	"errors"
	"fmt"
	"io"
	"log"
)

// tag::example[]
func transfer() error {
	r, w := io.Pipe()
	done := make(chan error, 1)
	go func() {
		_, err := w.Write([]byte("ABCD"))
		w.CloseWithError(err)
		done <- err
	}()
	p := make([]byte, 2)
	var readErr error
	for {
		n, err := r.Read(p)
		fmt.Printf("read: %d %q %v\n", n, p[:n], err)
		if err != nil {
			if err != io.EOF {
				readErr = err
			}
			break
		}
	}
	closeErr := r.Close()
	return errors.Join(readErr, closeErr, <-done)
}

// end::example[]

func main() {
	if err := transfer(); err != nil {
		log.Fatal(err)
	}
}
