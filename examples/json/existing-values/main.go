package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::existing[]
type point struct{ X, Y int }

func decodeOver(w io.Writer, name string,
	decode func(string, any) error) error {
	n, p := 7, point{1, 1}
	items := []point{{1, 1}}
	var boxed any = point{1, 1}
	if err := errors.Join(
		decode(`null`, &n),
		decode(`null`, &p),
		decode(`[{"Y":2}]`, &items),
		decode(`{"Y":2}`, &boxed),
	); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s null=%d %v items=%v\n   any=%T %v\n",
		name, n, p, items, boxed, boxed)
	return nil
}

// end::existing[]

func run(w io.Writer) error {
	// tag::existing-use[]
	if err := decodeOver(w, "v1", func(s string, v any) error {
		return json.Unmarshal([]byte(s), v)
	}); err != nil {
		return err
	}
	return decodeOver(w, "v2", func(s string, v any) error {
		return jsonv2.Unmarshal([]byte(s), v)
	})
	// end::existing-use[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
