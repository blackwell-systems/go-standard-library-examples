package main

import (
	"bytes"
	"compress/bzip2"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// Made with bzip2 -9 from "station=cedar\ncount=7\n" and from 4 MiB of zeros.
const (
	sampleHex = "425a6839314159265359ce7527d5000008c980001000822e" +
		"219e002000228da4c9b53d0400002c11f308aa7fda7526c4" +
		"e0bb9229c2848673a93ea8"
	zerosHex = "425a68393141592653595602e2880020204800c000000400" +
		"08200030cc0529a60201b10201e2ee48a70a120ac05c5100"
)

// tag::bzip2-read[]
func expand(src io.Reader, dst io.Writer) error {
	r := bzip2.NewReader(src)
	_, err := io.Copy(dst, r)
	return err
}

// end::bzip2-read[]

// tag::bzip2-use[]
func run(out io.Writer) error {
	sample, err := hex.DecodeString(sampleHex)
	if err != nil {
		return err
	}
	zeros, err := hex.DecodeString(zerosHex)
	if err != nil {
		return err
	}
	damaged := bytes.Clone(sample)
	damaged[10] ^= 1 // the first byte of the block's checksum

	for _, c := range []struct {
		name string
		data []byte
	}{
		{"one file", sample},
		{"two files", append(bytes.Clone(sample), sample...)},
		{"extra newline", append(bytes.Clone(sample), '\n')},
		{"damaged", damaged},
		{"zeros", zeros},
	} {
		var dst bytes.Buffer
		err := expand(bytes.NewReader(c.data), &dst)
		fmt.Fprintf(out, "%s: %d to %d bytes, %v\n",
			c.name, len(c.data), dst.Len(), err)
	}
	return nil
}

// end::bzip2-use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
