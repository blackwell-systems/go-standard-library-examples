package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::classify[]
func classify(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, strconv.ErrSyntax):
		return "syntax"
	case errors.Is(err, strconv.ErrRange):
		return "range"
	default:
		return "other"
	}
}

// end::classify[]

func run(w io.Writer) error {
	// tag::classify-use[]
	_, syntax := strconv.Atoi("12a")
	_, tooLarge := strconv.ParseUint("65536", 10, 16)
	_, badBase := strconv.ParseInt("12", 1, 64)
	for _, err := range []error{syntax, tooLarge, badBase} {
		e, ok := errors.AsType[*strconv.NumError](err)
		if !ok {
			return err
		}
		fmt.Fprintf(w, "%s: %s, %q, %v\n",
			classify(err), e.Func, e.Num, e.Err)
	}
	// end::classify-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
