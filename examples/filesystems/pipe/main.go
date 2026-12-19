package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

// tag::pipe-transfer[]
func transfer(data []byte) (received []byte, err error) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	var wg sync.WaitGroup
	var sendErr error
	wg.Go(func() {
		_, writeErr := writer.Write(data)
		sendErr = errors.Join(writeErr, writer.Close())
	})
	received, readErr := io.ReadAll(reader)
	closeErr := reader.Close()
	wg.Wait()
	return received, errors.Join(readErr, closeErr, sendErr)
}

// end::pipe-transfer[]

func run(w io.Writer) error {
	data, err := transfer([]byte("pipe data"))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "received=%q\n", data)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
