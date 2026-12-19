package main

import (
	"fmt"
	"index/suffixarray"
	"io"
	"os"
	"regexp"
)

// tag::literal-indexed[]
func run(w io.Writer) error {
	source := []byte("banana")
	idx := suffixarray.New(source)
	re := regexp.MustCompile("ana")
	direct := re.FindAllIndex(source, -1)
	indexed := idx.FindAllIndex(re, -1)
	_, err := fmt.Fprintf(w, "direct=%v indexed=%v\n",
		direct, indexed)
	return err
}

// end::literal-indexed[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
