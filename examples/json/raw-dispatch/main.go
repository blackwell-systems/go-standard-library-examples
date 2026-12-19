package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// tag::envelope[]
type Envelope struct {
	Kind string          `json:"kind"`
	Body json.RawMessage `json:"body"`
}

type Reading struct {
	Value int `json:"value"`
}

// end::envelope[]

// tag::dispatch[]
func readEnvelope(data []byte) (Reading, error) {
	var env Envelope
	if err := json.Unmarshal(data, &env); err != nil {
		return Reading{}, err
	}
	if env.Kind != "reading" || len(env.Body) == 0 ||
		string(env.Body) == "null" {
		return Reading{}, fmt.Errorf("unsupported envelope")
	}
	var v Reading
	if err := json.Unmarshal(env.Body, &v); err != nil {
		return Reading{}, err
	}
	return v, nil
}

// end::dispatch[]

func run(w io.Writer) error {
	v, err := readEnvelope([]byte(`{"kind":"reading","body":{"value":7}}`))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "reading=%d\n", v.Value)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
