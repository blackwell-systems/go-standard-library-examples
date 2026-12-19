package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"unsafe"
)

func run(w io.Writer) error {
	// tag::bridge[]
	a := [3]int{1, 2, 3}
	number := reflect.TypeFor[int]()

	// Both addresses come from typed pointers into a,
	// and a holds exactly three values of type int.
	first := reflect.NewAt(number, unsafe.Pointer(&a[0])).Elem()
	all := reflect.SliceAt(number, unsafe.Pointer(&a[0]), len(a))
	first.SetInt(7)
	all.Index(2).SetInt(9)
	fmt.Fprintf(w, "array=%v length=%d capacity=%d\n",
		a, all.Len(), all.Cap())
	// end::bridge[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
