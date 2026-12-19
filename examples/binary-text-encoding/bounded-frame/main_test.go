package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"testing"
	"testing/iotest"
)

func TestFrames(t *testing.T) {
	var raw []byte
	inputs := [][]byte{nil, []byte("go"), bytes.Repeat([]byte{0xA5}, maxPayload)}
	for _, payload := range inputs {
		var err error
		raw, err = appendFrame(raw, payload)
		if err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(raw[:10], []byte{0, 0, 0, 0, 0, 0, 0, 2, 'g', 'o'}) {
		t.Fatal(raw[:10])
	}
	r := iotest.OneByteReader(bytes.NewReader(raw))
	for _, want := range inputs {
		got, err := readFrame(r)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal(len(got), err)
		}
	}
	if got, err := readFrame(r); got != nil || !errors.Is(err, io.EOF) {
		t.Fatal(got, err)
	}
}

func TestLimitsAndUnreadPayload(t *testing.T) {
	for _, size := range []uint32{maxPayload + 1, ^uint32(0)} {
		raw := binary.BigEndian.AppendUint32(nil, size)
		r := bytes.NewReader(append(raw, 0xA5))
		got, err := readFrame(r)
		if got != nil || !errors.Is(err, errTooLarge) || r.Len() != 1 {
			t.Fatal(size, got, err, r.Len())
		}
	}
	prefix := []byte{0xA5}
	out, err := appendFrame(prefix, make([]byte, maxPayload+1))
	if !errors.Is(err, errTooLarge) || !bytes.Equal(out, prefix) {
		t.Fatal(out, err)
	}
}

func TestTruncationDiscardsStagedPayload(t *testing.T) {
	for _, raw := range [][]byte{
		{0}, {0, 0, 0, 2}, {0, 0, 0, 2, 'g'},
	} {
		got, err := readFrame(bytes.NewReader(raw))
		if got != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal(raw, got, err)
		}
	}
}

type failingReader struct {
	err error
}

func (r failingReader) Read([]byte) (int, error) {
	return 0, r.err
}

func TestPayloadError(t *testing.T) {
	sentinel := errors.New("injected")
	r := io.MultiReader(bytes.NewReader([]byte{0, 0, 0, 2, 'g'}),
		failingReader{sentinel})
	got, err := readFrame(r)
	if got != nil || !errors.Is(err, sentinel) {
		t.Fatal(got, err)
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
