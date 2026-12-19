package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestPipeline(t *testing.T) {
	for _, input := range []string{"", "Go library", strings.Repeat("abc", 10000)} {
		var dst bytes.Buffer
		digest, err := compress(&dst, strings.NewReader(input))
		want := sha256.Sum256([]byte(input))
		if err != nil || !bytes.Equal(digest, want[:]) {
			t.Fatalf("digest %x, err %v", digest, err)
		}
		data, err := restore(&dst)
		if err != nil || string(data) != input {
			t.Fatalf("restored %d bytes, err %v", len(data), err)
		}
	}
}

type failingStream struct{ err error }

func (f failingStream) Read([]byte) (int, error)  { return 0, f.err }
func (f failingStream) Write([]byte) (int, error) { return 0, f.err }

func TestPipelineFailures(t *testing.T) {
	failure := errors.New("stream failure")
	for _, tc := range []struct {
		dst io.Writer
		src io.Reader
	}{
		{io.Discard, failingStream{failure}},
		{failingStream{failure}, strings.NewReader("abc")},
		{failingStream{failure}, strings.NewReader("")},
	} {
		digest, err := compress(tc.dst, tc.src)
		if digest != nil || !errors.Is(err, failure) {
			t.Fatalf("digest %x, err %v", digest, err)
		}
	}
}

func TestEncodedDigest(t *testing.T) {
	var dst bytes.Buffer
	digest, err := compressEncoded(&dst, strings.NewReader("Go library"))
	want := sha256.Sum256(dst.Bytes())
	if err != nil || !bytes.Equal(digest, want[:]) {
		t.Fatalf("digest %x, err %v", digest, err)
	}
	data, err := restore(&dst)
	if err != nil || string(data) != "Go library" {
		t.Fatalf("restored %q, err %v", data, err)
	}
}

func TestTruncatedGzip(t *testing.T) {
	var dst bytes.Buffer
	if _, err := compress(&dst, strings.NewReader("Go library")); err != nil {
		t.Fatal(err)
	}
	truncated := dst.Bytes()[:dst.Len()-1]
	_, err := restore(bytes.NewReader(truncated))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, want unexpected EOF", err)
	}
}
