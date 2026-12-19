package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// tag::optional[]
type Optional[T any] struct {
	Present bool
	Null    bool
	Value   T
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	next := Optional[T]{Present: true}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		next.Null = true
	} else if err := json.Unmarshal(data, &next.Value); err != nil {
		return err
	}
	*o = next
	return nil
}

// end::optional[]

// tag::fresh[]
func readPatch(data []byte) (Optional[bool], error) {
	var patch struct {
		Enabled Optional[bool] `json:"enabled"`
	}
	if err := json.Unmarshal(data, &patch); err != nil {
		return Optional[bool]{}, err
	}
	return patch.Enabled, nil
}

// end::fresh[]

func run(w io.Writer) error {
	for _, data := range []string{
		"{}", `{"enabled":null}`, `{"enabled":false}`, `{"enabled":true}`,
	} {
		v, err := readPatch([]byte(data))
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%s present=%t null=%t value=%t\n",
			data, v.Present, v.Null, v.Value); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
