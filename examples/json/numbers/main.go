package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::number-spelling[]
func readNumber(text string) (json.Number, error) {
	d := json.NewDecoder(strings.NewReader(text))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return "", err
	}
	n, ok := v.(json.Number)
	if !ok {
		return "", fmt.Errorf("expected JSON number")
	}
	return n, nil
}

// end::number-spelling[]

// tag::checked-number[]
func asInteger(text string) (int64, error) {
	n, err := readNumber(text)
	if err != nil {
		return 0, err
	}
	return n.Int64()
}

// end::checked-number[]

func run(w io.Writer) error {
	const text = "9007199254740993"
	var dynamic any
	if err := json.Unmarshal([]byte(text), &dynamic); err != nil {
		return err
	}
	n, err := readNumber(text)
	if err != nil {
		return err
	}
	exact, err := n.Int64()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "float=%.0f spelling=%s\ninteger=%d\n",
		dynamic, n.String(), exact)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
