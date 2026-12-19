package main

import (
	"errors"
	"fmt"
	"io/fs"
)

// tag::example[]
func main() {
	cause := &fs.PathError{
		Op: "read", Path: "input", Err: fs.ErrPermission,
	}
	err := fmt.Errorf("decode: %w", cause)
	if path, ok := errors.AsType[*fs.PathError](err); ok {
		fmt.Println("path:", path.Path)
	}
	missing, ok := errors.AsType[*fs.PathError](fs.ErrInvalid)
	fmt.Println("absent:", missing == nil, ok)
}

// end::example[]
