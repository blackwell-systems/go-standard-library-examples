package main

import (
	"errors"
	"fmt"
	"io/fs"
)

// tag::tree[]
func failures() error {
	read := &fs.PathError{
		Op: "read", Path: "input", Err: fs.ErrPermission,
	}
	closeErr := &fs.PathError{
		Op: "close", Path: "output", Err: fs.ErrInvalid,
	}
	return errors.Join(fmt.Errorf("decode: %w", read), closeErr)
}

// end::tree[]

// tag::example[]
func main() {
	err := failures()
	fmt.Println(err)
	var path *fs.PathError
	_, direct := err.(*fs.PathError)
	fmt.Println("direct:", direct)
	if errors.As(err, &path) {
		fmt.Println("first path:", path.Path)
	}
	fmt.Println("permission:", errors.Is(err, fs.ErrPermission))
	fmt.Println("invalid:", errors.Is(err, fs.ErrInvalid))
	fmt.Println("single unwrap:", errors.Unwrap(err) == nil)
	fmt.Println("all nil:", errors.Join(nil, nil) == nil)
}

// end::example[]
