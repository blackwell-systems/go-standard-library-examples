package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"testing"
)

func sample(t *testing.T) []byte {
	t.Helper()
	b, err := pair()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDefaultConcatenation(t *testing.T) {
	r, err := gzip.NewReader(bytes.NewReader(sample(t)))
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "firstsecond" || r.Name != "one" {
		t.Fatal(string(got), r.Name, err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestResetRestoresDefault(t *testing.T) {
	b := sample(t)
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	r.Multistream(false)
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "first" {
		t.Fatal(string(got), err)
	}
	if err := r.Reset(bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
	got, err = io.ReadAll(r)
	if err != nil || string(got) != "firstsecond" {
		t.Fatal(string(got), err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestExplicitMembersAndEOF(t *testing.T) {
	src := bufio.NewReader(bytes.NewReader(sample(t)))
	var out bytes.Buffer
	if err := readTwo(&out, src); err != nil || out.String() != "one: \"first\"\ntwo: \"second\"\n" {
		t.Fatal(out.String(), err)
	}
	if _, err := gzip.NewReader(src); err != io.EOF {
		t.Fatal(err)
	}
}

func TestTrailingData(t *testing.T) {
	for _, tc := range []struct {
		tail string
		want error
	}{{"TAIL", io.ErrUnexpectedEOF}, {"0123456789", gzip.ErrHeader}} {
		r, err := gzip.NewReader(bytes.NewReader(append(sample(t), tc.tail...)))
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(r)
		if string(got) != "firstsecond" || !errors.Is(err, tc.want) {
			t.Fatal(tc.tail, string(got), err)
		}
		_ = r.Close()
	}
}

type readerOnly struct{ r *bytes.Reader }

func (r readerOnly) Read(p []byte) (int, error) { return r.r.Read(p) }

func TestReadAhead(t *testing.T) {
	var b bytes.Buffer
	if err := writeMembers(&b, member{"one", "first"}); err != nil {
		t.Fatal(err)
	}
	memberSize := b.Len()
	b.WriteString("TAIL")
	src := bytes.NewReader(b.Bytes())
	r, err := gzip.NewReader(readerOnly{src})
	if err != nil {
		t.Fatal(err)
	}
	r.Multistream(false)
	got, err := io.ReadAll(r)
	if string(got) != "first" || err != nil {
		t.Fatal(string(got), err)
	}
	// Read-ahead beyond the member is a pinned observation, not a byte-count contract.
	if b.Len()-src.Len() <= memberSize {
		t.Fatal("expected read-ahead", src.Len())
	}
	if err := r.Close(); err != nil {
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
