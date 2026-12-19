package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
)

// tag::narrow[]
func narrow(n int64) (int8, error) {
	v := reflect.New(reflect.TypeFor[int8]()).Elem()
	if v.OverflowInt(n) {
		return 0, errors.New("out of range")
	}
	v.SetInt(n)
	return int8(v.Int()), nil
}

// end::narrow[]

// tag::convert[]
func pair(s []int) ([2]int, error) {
	v := reflect.ValueOf(s)
	t := reflect.TypeFor[[2]int]()
	if !v.CanConvert(t) {
		return [2]int{}, errors.New("short slice")
	}
	return v.Convert(t).Interface().([2]int), nil
}

// end::convert[]

func run(w io.Writer) error {
	// tag::show-narrow[]
	for _, n := range []int64{127, 128} {
		v, err := narrow(n)
		fmt.Fprintf(w, "narrow %d: %d, %v\n", n, v, err)
	}
	var unchecked int8
	reflect.ValueOf(&unchecked).Elem().SetInt(128)
	fmt.Fprintln(w, "without the check:", unchecked)
	// end::show-narrow[]

	// tag::show-convert[]
	s := []int{3, 5}
	copied, err := pair(s)
	if err != nil {
		return err
	}
	view := reflect.ValueOf(s).
		Convert(reflect.TypeFor[*[2]int]()).Interface().(*[2]int)
	s[0] = 9
	fmt.Fprintf(w, "array=%v pointer to array=%v\n", copied, *view)

	_, err = pair([]int{3})
	fmt.Fprintln(w, "one element:", err)

	text := reflect.ValueOf(65).Convert(reflect.TypeFor[string]())
	fmt.Fprintf(w, "65 as a string: %q\n", text.String())
	// end::show-convert[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
