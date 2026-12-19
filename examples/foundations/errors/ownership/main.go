package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// tag::fixture[]
var errClose = errors.New("close failed")

type source struct {
	*strings.Reader
	closeErr error
	closed   int
}

func (s *source) Close() error {
	s.closed++
	return s.closeErr
}

// end::fixture[]

// tag::function[]
func checkHeader(open func() (io.ReadCloser, error)) (err error) {
	r, err := open()
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := r.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()
	var header [4]byte
	_, err = io.ReadFull(r, header[:])
	return err
}

// end::function[]

// tag::example[]
func main() {
	s := &source{Reader: strings.NewReader("AB"), closeErr: errClose}
	err := checkHeader(func() (io.ReadCloser, error) { return s, nil })
	fmt.Println("truncated:", errors.Is(err, io.ErrUnexpectedEOF))
	fmt.Println("close failed:", errors.Is(err, errClose))
	fmt.Println("close calls:", s.closed)
}

// end::example[]
