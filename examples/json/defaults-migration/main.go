package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"os"
	"time"
)

// tag::nil-defaults[]
func nilDefaults() ([]byte, []byte, error) {
	var v struct {
		Items []int          `json:"items"`
		Index map[string]int `json:"index"`
	}
	old, err := json.Marshal(v)
	if err != nil {
		return nil, nil, err
	}
	current, err := jsonv2.Marshal(v)
	return old, current, err
}

// end::nil-defaults[]

// tag::duration-policy[]
func durationNano(v time.Duration) ([]byte, error) {
	return jsonv2.Marshal(v, json.FormatDurationAsNano(true))
}

// end::duration-policy[]

func run(w io.Writer) error {
	old, current, err := nilDefaults()
	if err != nil {
		return err
	}
	nano, err := durationNano(90 * time.Second)
	if err != nil {
		return err
	}
	_, defaultErr := jsonv2.Marshal(90 * time.Second)
	_, err = fmt.Fprintf(w, "v1=%s\nv2=%s\nduration default rejects=%t nano=%s\n",
		old, current, defaultErr != nil, nano)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
