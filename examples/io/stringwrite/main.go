package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
)

// tag::writers[]
type traced struct {
	bytes.Buffer
}

func (w *traced) Write(p []byte) (int, error) {
	fmt.Println("Write")
	return w.Buffer.Write(p)
}

func (w *traced) WriteString(s string) (int, error) {
	fmt.Println("WriteString")
	return w.Buffer.WriteString(s)
}

type writerOnly struct{ io.Writer }

// end::writers[]

// tag::example[]
func run() error {
	var w traced
	if err := w.WriteByte('A'); err != nil {
		return err
	}
	for _, dst := range []io.Writer{&w, writerOnly{&w}} {
		n, err := io.WriteString(dst, "\u00e9")
		if err != nil {
			return err
		}
		fmt.Printf("wrote %d bytes\n", n)
	}
	fmt.Printf("buffer: %x\n", w.Bytes())
	return nil
}

// end::example[]

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
