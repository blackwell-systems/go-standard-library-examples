package main

import (
	"fmt"
	"io"
	"maps"
	"os"
)

// tag::shallow-map[]
func shallow() (int, int) {
	source := map[string][]int{"x": {1, 2}}
	cloned := maps.Clone(source)
	cloned["x"][0] = 7
	cloned["x"] = []int{9}
	return source["x"][0], cloned["x"][0]
}

// end::shallow-map[]

func run(w io.Writer) error {
	original, clone := shallow()
	if _, err := fmt.Fprintf(w, "source=%d clone=%d\n",
		original, clone); err != nil {
		return err
	}
	dst := map[string]int{"a": 1, "b": 2}
	maps.Copy(dst, map[string]int{"a": 3})
	maps.DeleteFunc(dst, func(_ string, v int) bool { return v < 3 })
	_, err := fmt.Fprintf(w, "a=%d length=%d\n", dst["a"], len(dst))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
