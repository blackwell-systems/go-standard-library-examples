package main

import (
	"errors"
	"fmt"
	"io/fs"
)

// tag::custom[]
type FeatureError struct{ Feature string }

func (e FeatureError) Error() string {
	return e.Feature + ": unavailable"
}

func (e FeatureError) Is(target error) bool {
	return target == errors.ErrUnsupported
}

// end::custom[]

// tag::example[]
func main() {
	cause := fs.ErrNotExist
	text := fmt.Errorf("load: %v", cause)
	wrap := fmt.Errorf("load: %w", cause)
	fmt.Println("same text:", text.Error() == wrap.Error())
	fmt.Println("text matches:", errors.Is(text, cause))
	fmt.Println("wrap matches:", errors.Is(wrap, cause))
	fmt.Println("one step:", errors.Unwrap(wrap) == cause)

	feature := FeatureError{Feature: "rename"}
	unsupported := errors.Is(feature, errors.ErrUnsupported)
	fmt.Println("unsupported:", unsupported)
	fmt.Println("no child:", errors.Unwrap(feature) == nil)
}

// end::example[]
