package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::bounded-document[]
var (
	errLimit = errors.New("document exceeds byte limit")
	errNull  = errors.New("document is null")
)

func decodeBounded(r io.Reader, dst *int, limit int64) error {
	if limit < 0 || limit > 1<<20 {
		return fmt.Errorf("invalid byte limit %d", limit)
	}
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return err
	}
	if int64(len(data)) > limit {
		return errLimit
	}
	var next *int
	if err := json.Unmarshal(data, &next); err != nil {
		return err
	}
	if next == nil {
		return errNull
	}
	*dst = *next
	return nil
}

// end::bounded-document[]

func run(w io.Writer) error {
	// tag::bounded-use[]
	value := 9
	for _, text := range []string{"12345", "1 2", "null", "42"} {
		err := decodeBounded(strings.NewReader(text), &value, 4)
		fmt.Fprintf(w, "%-5s value=%d err=%v\n", text, value, err)
	}
	// end::bounded-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
