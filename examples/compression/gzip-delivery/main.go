package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::layered-delivery[]
func deliver(dst io.Writer, input []byte) error {
	outer := bufio.NewWriter(dst)
	w := gzip.NewWriter(outer)
	_, err := w.Write(input)
	if err == nil {
		err = w.Flush()
	}
	if err := errors.Join(err, w.Close()); err != nil {
		return err
	}
	return outer.Flush()
}

// end::layered-delivery[]

func run(out io.Writer) error {
	var dst bytes.Buffer
	outer := bufio.NewWriter(&dst)
	w := gzip.NewWriter(outer)
	_, err := io.WriteString(w, "cedar")
	if err == nil {
		err = w.Flush()
	}
	if err := errors.Join(err, w.Close()); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "before outer flush: empty=%t\n", dst.Len() == 0); err != nil {
		return err
	}
	if err := outer.Flush(); err != nil {
		return err
	}
	r, err := gzip.NewReader(&dst)
	if err != nil {
		return err
	}
	data, err := io.ReadAll(r)
	if err := errors.Join(err, r.Close()); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "after outer flush: restored=%q\n", data)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
