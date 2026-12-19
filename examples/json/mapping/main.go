package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// tag::value-type[]
type Reading struct {
	Name  string  `json:"name"`
	Count int     `json:"count"`
	Ready bool    `json:"ready"`
	Raw   []byte  `json:"raw"`
	Ratio float64 `json:"ratio"`
}

// end::value-type[]

// tag::value-roundtrip[]
func roundTrip(v Reading) (Reading, []byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return Reading{}, nil, err
	}
	var out Reading
	if err := json.Unmarshal(data, &out); err != nil {
		return Reading{}, nil, err
	}
	return out, data, nil
}

// end::value-roundtrip[]

func run(w io.Writer) error {
	v := Reading{Name: "go", Count: 3, Ready: true,
		Raw: []byte{1, 2}, Ratio: 0.5}
	got, data, err := roundTrip(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\nname=%s count=%d raw=% x\n",
		data, got.Name, got.Count, got.Raw)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
