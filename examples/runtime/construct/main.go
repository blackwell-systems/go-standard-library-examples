package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
)

func run(w io.Writer) error {
	// tag::construct[]
	number := reflect.TypeFor[int]()
	text := reflect.TypeFor[string]()
	in, out := []reflect.Type{text}, []reflect.Type{number}
	record := reflect.StructOf([]reflect.StructField{
		{Name: "Count", Type: number, Tag: `json:"count"`},
	})
	for _, t := range []reflect.Type{
		reflect.PointerTo(number),
		reflect.ArrayOf(2, number),
		reflect.SliceOf(number),
		reflect.MapOf(text, number),
		reflect.ChanOf(reflect.RecvDir, number),
		reflect.FuncOf(in, out, false),
		record,
	} {
		fmt.Fprintln(w, t)
	}
	same := reflect.SliceOf(number) == reflect.TypeFor[[]int]()
	fmt.Fprintln(w, "same slice type:", same)

	p := reflect.New(record)
	p.Elem().Field(0).SetInt(7)
	fmt.Fprintf(w, "new record: %+v\n", p.Elem())
	// end::construct[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
