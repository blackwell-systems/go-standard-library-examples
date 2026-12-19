package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// tag::source[]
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

// end::source[]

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
	for _, s := range []*source{
		{Reader: strings.NewReader("ABCD")},
		{Reader: strings.NewReader("ABCD"), closeErr: errClose},
		{Reader: strings.NewReader("AB")},
		{Reader: strings.NewReader("AB"), closeErr: errClose},
	} {
		open := func() (io.ReadCloser, error) { return s, nil }
		err := checkHeader(open)
		fmt.Printf("truncated=%t close failed=%t close calls=%d\n",
			errors.Is(err, io.ErrUnexpectedEOF),
			errors.Is(err, errClose), s.closed)
	}
	err := checkHeader(func() (io.ReadCloser, error) {
		return nil, errors.New("open failed")
	})
	fmt.Println("not acquired:", err)
}

// end::example[]
