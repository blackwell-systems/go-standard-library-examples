package main

import (
	"bytes"
	"compress/flate"
	"io"
	"testing"
)

func TestInvalidFlateLevels(t *testing.T) {
	for _, level := range []int{-3, 10} {
		var b bytes.Buffer
		w, err := flate.NewWriter(&b, level)
		if w != nil || err == nil || b.Len() != 0 {
			t.Fatal(level, w, err)
		}
		w, err = flate.NewWriterDict(&b, level, []byte("cedar"))
		if w != nil || err == nil || b.Len() != 0 {
			t.Fatal(level, w, err)
		}
	}
}

type readOnly struct{ src *bytes.Reader }

func (r readOnly) Read(p []byte) (int, error) { return r.src.Read(p) }

func TestRawReadAhead(t *testing.T) {
	frame := []byte{1, 5, 0, 0xfa, 0xff, 'c', 'e', 'd', 'a', 'r', 'T', 'A', 'I', 'L'}
	direct, wrapped := bytes.NewReader(frame), bytes.NewReader(frame)
	for _, src := range []io.Reader{direct, readOnly{wrapped}} {
		r := flate.NewReader(src)
		got, err := io.ReadAll(r)
		if err != nil || string(got) != "cedar" {
			t.Fatal(got, err)
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if direct.Len() != 4 || wrapped.Len() >= direct.Len() {
		t.Fatal(direct.Len(), wrapped.Len())
	}
}
