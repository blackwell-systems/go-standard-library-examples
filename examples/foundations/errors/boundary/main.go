package main

import (
	"errors"
	"fmt"
	"io/fs"
	"testing/fstest"
)

// tag::contract[]
var ErrMissing = errors.New("record missing")
var ErrUnavailable = errors.New("record unavailable")

type Lookup func(name string) (string, error)

func fromFS(store fs.FS) Lookup {
	return func(name string) (string, error) {
		data, err := fs.ReadFile(store, name)
		switch {
		case err == nil:
			return string(data), nil
		case errors.Is(err, fs.ErrNotExist):
			return "", fmt.Errorf("lookup %q: %w", name, ErrMissing)
		default:
			return "", fmt.Errorf("lookup %q: %w", name, ErrUnavailable)
		}
	}
}

// end::contract[]

// tag::memory[]
func fromMemory(store map[string]string) Lookup {
	return func(name string) (string, error) {
		if value, ok := store[name]; ok {
			return value, nil
		}
		return "", fmt.Errorf("lookup %q: %w", name, ErrMissing)
	}
}

func describe(lookup Lookup, name string) string {
	value, err := lookup(name)
	switch {
	case err == nil:
		return value
	case errors.Is(err, ErrMissing):
		return "not found"
	default:
		return "lookup failed"
	}
}

// end::memory[]

// tag::example[]
func main() {
	files := fstest.MapFS{"a": {Data: []byte("alpha")}}
	memory := map[string]string{"a": "alpha"}
	for _, lookup := range []Lookup{fromFS(files), fromMemory(memory)} {
		fmt.Println(describe(lookup, "a"), describe(lookup, "b"))
	}
	_, err := fromFS(files)("b")
	fmt.Println("domain missing:", errors.Is(err, ErrMissing))
	fmt.Println("filesystem missing:", errors.Is(err, fs.ErrNotExist))
	var path *fs.PathError
	fmt.Println("filesystem type:", errors.As(err, &path))
}

// end::example[]
