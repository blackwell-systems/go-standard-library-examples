package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
)

// tag::compress[]
func compress(dst io.Writer, src io.Reader) ([]byte, error) {
	zw := gzip.NewWriter(dst)
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(zw, h), src); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

// end::compress[]

// tag::encoded[]
func compressEncoded(dst io.Writer, src io.Reader) ([]byte, error) {
	h := sha256.New()
	zw := gzip.NewWriter(io.MultiWriter(dst, h))
	if _, err := io.Copy(zw, src); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

// end::encoded[]

// tag::restore[]
func restore(src io.Reader) (data []byte, err error) {
	zr, err := gzip.NewReader(src)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, zr.Close()) }()
	return io.ReadAll(zr)
}

// end::restore[]

// tag::example[]
func main() {
	var dst bytes.Buffer
	const input = "Go library\n"
	digest, err := compress(&dst, strings.NewReader(input))
	if err != nil {
		log.Fatal(err)
	}
	data, err := restore(&dst)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("sha256 prefix: %x\n", digest[:8])
	fmt.Println("restored:", string(data) == input)

	var encoded bytes.Buffer
	src := strings.NewReader(input)
	digest, err = compressEncoded(&encoded, src)
	if err != nil {
		log.Fatal(err)
	}
	want := sha256.Sum256(encoded.Bytes())
	matches := bytes.Equal(digest, want[:])
	fmt.Println("compressed digest matches:", matches)
}

// end::example[]
