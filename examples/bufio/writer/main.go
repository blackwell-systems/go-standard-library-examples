package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::delivery[]
func delivery() error {
	var dst bytes.Buffer
	w := bufio.NewWriterSize(&dst, 8)
	n, err := w.WriteString("record")
	if err != nil {
		return err
	}
	fmt.Println("accepted:", n, "buffered:", w.Buffered())
	fmt.Printf("before: %q\n", dst.String())
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Printf("after: %q\n", dst.String())
	return nil
}

// end::delivery[]

type partialWriter struct{ bytes.Buffer }

func (w *partialWriter) Write(p []byte) (int, error) {
	return w.Buffer.Write(p[:min(2, len(p))])
}

// tag::failure[]
func failure() error {
	var dst partialWriter
	w := bufio.NewWriterSize(&dst, 8)
	if _, err := w.Write([]byte("record")); err != nil {
		return err
	}
	err := w.Flush()
	fmt.Println("flush:", errors.Is(err, io.ErrShortWrite))
	fmt.Printf("delivered: %q pending: %d\n", dst.String(),
		w.Buffered())
	n, err := w.WriteString("next")
	fmt.Println("later:", n, errors.Is(err, io.ErrShortWrite))
	var replacement bytes.Buffer
	w.Reset(&replacement)
	fmt.Println("after reset:", w.Buffered())
	return w.Flush()
}

// end::failure[]

// tag::append[]
func appendRecord() error {
	var dst bytes.Buffer
	w := bufio.NewWriterSize(&dst, 16)
	p := w.AvailableBuffer()
	p = strconv.AppendInt(p, 42, 10)
	p = append(p, '\n')
	fmt.Println("before commit:", w.Buffered())
	if _, err := w.Write(p); err != nil {
		return err
	}
	fmt.Println("after commit:", w.Buffered())
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Printf("output: %q\n", dst.String())
	return nil
}

// end::append[]

func main() {
	for _, demo := range []func() error{delivery, failure, appendRecord} {
		if err := demo(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
