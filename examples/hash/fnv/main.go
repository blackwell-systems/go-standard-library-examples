package main

import (
	"fmt"
	"hash"
	"hash/fnv"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::variants[]
	for _, v := range []struct {
		name string
		hash hash.Hash
	}{
		{"FNV-1", fnv.New32()}, {"FNV-1a", fnv.New32a()},
		{"FNV-1", fnv.New64()}, {"FNV-1a", fnv.New64a()},
		{"FNV-1", fnv.New128()}, {"FNV-1a", fnv.New128a()},
	} {
		io.WriteString(v.hash, "hello")
		fmt.Fprintf(w, "%3d bits %-6s %x\n",
			8*v.hash.Size(), v.name, v.hash.Sum(nil))
	}
	// end::variants[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
