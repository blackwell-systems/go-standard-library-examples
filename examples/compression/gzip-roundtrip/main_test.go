package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type ownedBuffer struct {
	bytes.Buffer
	closed bool
}

func (b *ownedBuffer) Close() error { b.closed = true; return nil }

type faultReader struct{ err error }

func (r faultReader) Read([]byte) (int, error) { return 0, r.err }

type faultWriter struct{ err error }

func (w faultWriter) Write([]byte) (int, error) { return 0, w.err }

func TestRoundTripAndOwnership(t *testing.T) {
	for _, input := range []string{"", "station=cedar\n", strings.Repeat("ab", 1000)} {
		src := &ownedBuffer{}
		src.WriteString(input)
		var encoded, decoded ownedBuffer
		if err := compress(&encoded, src); err != nil {
			t.Fatal(err)
		}
		if err := decompress(&decoded, &encoded); err != nil {
			t.Fatal(err)
		}
		if decoded.String() != input || src.closed || encoded.closed || decoded.closed {
			t.Fatal(decoded.String(), src.closed, encoded.closed, decoded.closed)
		}
	}
}

func TestSplitWrites(t *testing.T) {
	var b, got bytes.Buffer
	w := gzip.NewWriter(&b)
	for _, part := range []string{"sta", "tion", "=cedar"} {
		if _, err := io.WriteString(w, part); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := decompress(&got, &b); err != nil || got.String() != "station=cedar" {
		t.Fatal(got.String(), err)
	}
}

func TestOperationAndFinalizationErrors(t *testing.T) {
	inputErr := errors.New("input failed")
	outputErr := errors.New("output failed")
	err := compress(faultWriter{outputErr}, faultReader{inputErr})
	if !errors.Is(err, inputErr) || !errors.Is(err, outputErr) {
		t.Fatal(err)
	}
}

func TestPartialInputCanProduceValidMember(t *testing.T) {
	inputErr := errors.New("source failed")
	src := io.MultiReader(strings.NewReader("station"), faultReader{inputErr})
	var encoded, decoded bytes.Buffer
	if err := compress(&encoded, src); !errors.Is(err, inputErr) {
		t.Fatal(err)
	}
	// A complete member can represent an incomplete application input.
	// The caller must discard or stage the output when compress fails.
	if err := decompress(&decoded, &encoded); err != nil {
		t.Fatal(err)
	}
	if decoded.String() != "station" {
		t.Fatal(decoded.String())
	}
}

func TestDecompressDestinationFailure(t *testing.T) {
	var b bytes.Buffer
	if err := compress(&b, strings.NewReader("cedar")); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("destination failed")
	if err := decompress(faultWriter{sentinel}, &b); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
