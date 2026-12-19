package main

import (
	"bytes"
	"fmt"
	"go/format"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::format[]
	for _, src := range []string{
		"package p\nimport (\n\"os\"\n\"fmt\"\n)\n",
		"\nimport (\n\"os\"\n\"fmt\"\n)\n\n\n",
		"  x:=1\n\n",
		"package p\nfunc {",
	} {
		fmt.Fprintf(w, "%q\n", src)
		once, err := format.Source([]byte(src))
		if err != nil {
			fmt.Fprintln(w, "  error:", err)
			continue
		}
		twice, err := format.Source(once)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "  %q stable: %t\n", once,
			bytes.Equal(once, twice))
	}
	// end::format[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
