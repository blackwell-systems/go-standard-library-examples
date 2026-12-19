package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::usage[]
	f := flag.NewFlagSet("report", flag.ContinueOnError)
	f.SetOutput(w)
	f.Int("limit", 3, "stop after `count` items")
	f.String("title", "", "report title")
	f.Bool("q", false, "suppress progress")
	for _, arg := range []string{"-h", "-limit=x"} {
		err := f.Parse([]string{arg})
		fmt.Fprintf(w, "help=%t: %v\n\n",
			errors.Is(err, flag.ErrHelp), err)
	}
	name, text := flag.UnquoteUsage(f.Lookup("limit"))
	fmt.Fprintf(w, "%q %q\n", name, text)
	// end::usage[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
