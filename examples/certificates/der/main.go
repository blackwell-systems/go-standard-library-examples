package main

import (
	"bytes"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"fmt"
)

type record struct {
	ID   int
	Name string `asn1:"utf8"`
}

// tag::admit[]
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

func main() {
	raw, err := asn1.Marshal(record{7, "cedar"})
	if err != nil {
		panic(err)
	}
	envelope := pem.EncodeToMemory(&pem.Block{Type: "RECORD", Bytes: raw})
	r, err := decodeRecord(envelope)
	fmt.Printf("record: %d %s, accepted: %t\n", r.ID, r.Name, err == nil)
}
