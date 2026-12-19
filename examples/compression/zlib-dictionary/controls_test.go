package main

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/adler32"
	"io"
	"testing"
)

func TestDictionaryLifetimeAcrossReset(t *testing.T) {
	original := bytes.Repeat([]byte("cedar:count="), 30)
	changed := bytes.Repeat([]byte("maple:count="), 30)
	input := bytes.Repeat([]byte("cedar:count="), 5)
	for _, codec := range []string{"flate", "zlib"} {
		t.Run(codec, func(t *testing.T) {
			dict := bytes.Clone(original)
			var first, second bytes.Buffer
			var w interface {
				io.WriteCloser
				Reset(io.Writer)
			}
			var err error
			if codec == "flate" {
				w, err = flate.NewWriterDict(&first, flate.BestCompression, dict)
			} else {
				w, err = zlib.NewWriterLevelDict(&first, zlib.BestCompression, dict)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write(input); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			copy(dict, changed)
			w.Reset(&second)
			if _, err := w.Write(input); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			if codec == "flate" {
				r := flate.NewReaderDict(&second, original)
				got, err := io.ReadAll(r)
				if err != nil || !bytes.Equal(got, input) {
					t.Fatal(got, err)
				}
				if err := r.Close(); err != nil {
					t.Fatal(err)
				}
				return
			}
			if binary.BigEndian.Uint32(second.Bytes()[2:6]) != adler32.Checksum(changed) {
				t.Fatal("DICTID mismatch")
			}
			if _, err := zlib.NewReaderDict(bytes.NewReader(second.Bytes()), original); !errors.Is(err, zlib.ErrDictionary) {
				t.Fatal(err)
			}
			r, err := zlib.NewReaderDict(&second, changed)
			if err != nil {
				t.Fatal(err)
			}
			got, err := io.ReadAll(r)
			if !errors.Is(err, zlib.ErrChecksum) || bytes.Equal(got, input) {
				t.Fatal(got, err)
			}
			if err := r.Close(); !errors.Is(err, zlib.ErrChecksum) {
				t.Fatal(err)
			}
		})
	}
}
