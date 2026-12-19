package main

import (
	"bytes"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
)

// tag::admit[]
type record struct {
	ID   int
	Name string `asn1:"utf8"`
}

func decodeRecord(p []byte) (record, error) {
	if len(p) > 4096 {
		return record{}, errors.New("invalid envelope")
	}
	block, rest := pem.Decode(p)
	if block == nil || block.Type != "RECORD" ||
		len(block.Headers) != 0 || len(rest) != 0 {
		return record{}, errors.New("invalid block")
	}
	if !bytes.Equal(p, pem.EncodeToMemory(block)) {
		return record{}, errors.New("unexpected envelope spelling")
	}
	var r record
	trailing, err := asn1.Unmarshal(block.Bytes, &r)
	if err != nil || len(trailing) != 0 || r.ID <= 0 {
		return record{}, errors.New("invalid record")
	}
	canonical, err := asn1.Marshal(r)
	if err != nil || !bytes.Equal(canonical, block.Bytes) {
		return record{}, errors.New("unexpected representation")
	}
	return r, nil
}

// end::admit[]

func run(w io.Writer) error {
	der, err := asn1.Marshal(record{7, "cedar"})
	if err != nil {
		return err
	}
	longer, err := asn1.Marshal(struct {
		ID    int
		Name  string `asn1:"utf8"`
		Extra int
	}{7, "cedar", 1})
	if err != nil {
		return err
	}
	// tag::admit-use[]
	encode := func(der []byte) []byte {
		return pem.EncodeToMemory(
			&pem.Block{Type: "RECORD", Bytes: der})
	}
	good := encode(der)
	for _, c := range []struct {
		name string
		data []byte
	}{
		{"one block", good},
		{"two blocks", slices.Concat(good, good)},
		{"text before the block", slices.Concat([]byte("id 7\n"), good)},
		{"extra sequence member", encode(longer)},
	} {
		r, err := decodeRecord(c.data)
		fmt.Fprintf(w, "%s: %+v err=%v\n", c.name, r, err)
	}
	// end::admit-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
