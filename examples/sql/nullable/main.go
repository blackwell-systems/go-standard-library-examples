package main

import (
	"database/sql"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::nullable[]
	var height sql.Null[int64]
	for _, source := range []any{
		int64(7), nil, int64(0), int64(9), "tall",
	} {
		err := height.Scan(source)
		fmt.Fprintf(w, "%v: V=%d Valid=%t failed=%t\n",
			source, height.V, height.Valid, err != nil)
	}
	// end::nullable[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
