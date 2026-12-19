package main

import (
	"encoding/binary"
	"fmt"
	"hash/maphash"
	"io"
	"os"
	"strings"
)

// tag::equivalence[]
type key struct{ region, name string }

func canonical(k key) key {
	return key{strings.ToLower(k.region), strings.ToLower(k.name)}
}

type keyHasher struct{}

func (keyHasher) Equal(a, b key) bool {
	return canonical(a) == canonical(b)
}

func (keyHasher) Hash(h *maphash.Hash, k key) {
	k = canonical(k)
	for _, s := range []string{k.region, k.name} {
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(s)))
		h.Write(size[:])
		h.WriteString(s)
	}
}

// end::equivalence[]

func run(w io.Writer) error {
	// tag::use-hasher[]
	var f maphash.Hasher[key] = keyHasher{}
	seed := maphash.MakeSeed()
	sum := func(k key) uint64 {
		var h maphash.Hash
		h.SetSeed(seed)
		f.Hash(&h, k)
		return h.Sum64()
	}
	a, b := key{"US", "Ada"}, key{"us", "ADA"}
	fmt.Fprintln(w, "equal:", f.Equal(a, b),
		"same hash:", sum(a) == sum(b))
	fmt.Fprintln(w, "(ab,c) equal to (a,bc):",
		f.Equal(key{"ab", "c"}, key{"a", "bc"}))
	// end::use-hasher[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
