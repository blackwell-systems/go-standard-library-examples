package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func run(w io.Writer) error {
	// tag::lines[]
	l := log.New(w, "record: ", 0)
	l.Print("oak")
	l.Printf("count=%d\n", 2)
	l.Println("elm", 3)
	// end::lines[]
	// tag::properties[]
	l.SetPrefix("import: ")
	l.SetFlags(log.Lshortfile | log.Lmsgprefix)
	l.Print("done")
	fmt.Fprintf(w, "prefix=%q shortfile=%t\n",
		l.Prefix(), l.Flags()&log.Lshortfile != 0)
	// end::properties[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
