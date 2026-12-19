package main

import "fmt"

// tag::type[]
type InputError struct {
	Field string
}

func (e *InputError) Error() string {
	return "invalid " + e.Field
}

// end::type[]

// tag::example[]
func broken() error {
	var err *InputError
	return err
}

func validate(valid bool) error {
	if valid {
		return nil
	}
	return &InputError{Field: "header"}
}

func main() {
	fmt.Println("broken:", broken() == nil)
	fmt.Println("valid:", validate(true) == nil)
	fmt.Println("invalid:", validate(false))
}

// end::example[]
