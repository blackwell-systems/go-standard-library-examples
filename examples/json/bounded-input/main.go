package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var (
	errLimit = errors.New("document exceeds byte limit")
	errNull  = errors.New("document is null")
)

// tag::bounded-document[]
func decodeBounded(r io.Reader, dst *int, limit int64) error {
	if limit < 0 || limit > 1<<20 {
		return errLimit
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
	v := 9
	err := decodeBounded(strings.NewReader("123"), &v, 2)
	if _, writeErr := fmt.Fprintf(w, "oversize=%t value=%d\n",
		errors.Is(err, errLimit), v); writeErr != nil {
		return writeErr
	}
	if err := decodeBounded(strings.NewReader("42"), &v, 2); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "accepted=%d\n", v)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
