package main

import (
	"bytes"
	"encoding/gob"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
)

func encode(t *testing.T, values ...any) []byte {
	t.Helper()
	var b bytes.Buffer
	e := gob.NewEncoder(&b)
	for _, v := range values {
		if err := e.Encode(v); err != nil {
			t.Fatal(err)
		}
	}
	return b.Bytes()
}

func TestEvolution(t *testing.T) {
	data := encode(t, sent{ID: 7})
	for _, initial := range []received{{}, {Label: "old", State: "local"}} {
		got := initial
		d := gob.NewDecoder(bytes.NewReader(data))
		if err := transfer(d, &got); err != nil {
			t.Fatal(err)
		}
		initial.ID = 7
		if got != initial {
			t.Fatal(got, initial)
		}
	}
}

func TestCompatibilityErrors(t *testing.T) {
	data := encode(t, sent{ID: 40000})
	dst := received{ID: 9}
	if err := gob.NewDecoder(bytes.NewReader(data)).Decode(&dst); err == nil || dst.ID != 9 {
		t.Fatal(dst, err)
	}
	for _, dst := range []any{&struct{ ID uint64 }{}, &struct{ Other int }{}} {
		if err := gob.NewDecoder(bytes.NewReader(data)).Decode(dst); err == nil {
			t.Fatal("accepted incompatible destination", dst)
		}
	}
}

func TestMapAndSliceReuse(t *testing.T) {
	data := encode(t, map[string]int{"changed": 2}, []int{4, 5})
	d := gob.NewDecoder(bytes.NewReader(data))
	m := map[string]int{"changed": 1, "retained": 3}
	if err := d.Decode(&m); err != nil ||
		!reflect.DeepEqual(m, map[string]int{"changed": 2, "retained": 3}) {
		t.Fatal(m, err)
	}
	s := []int{9, 9, 9}
	alias := s
	if err := d.Decode(&s); err != nil ||
		!reflect.DeepEqual(s, []int{4, 5}) || &s[0] != &alias[0] {
		t.Fatal(s, alias, err)
	}
}

func TestStreamAndTruncation(t *testing.T) {
	var b bytes.Buffer
	e := gob.NewEncoder(&b)
	if err := e.Encode(sent{ID: 7}); err != nil {
		t.Fatal(err)
	}
	boundary := b.Len()
	if err := e.Encode(sent{ID: 8}); err != nil {
		t.Fatal(err)
	}
	data := b.Bytes()
	if len(data)-boundary >= boundary {
		t.Fatal("expected descriptor reuse in pinned stream")
	}
	for cut := 0; cut <= len(data); cut++ {
		d := gob.NewDecoder(bytes.NewReader(data[:cut]))
		var first, second sent
		err := d.Decode(&first)
		if err == nil {
			err = d.Decode(&second)
		}
		switch cut {
		case 0, boundary:
			if !errors.Is(err, io.EOF) {
				t.Fatal(cut, err)
			}
		case len(data):
			if err != nil || first.ID != 7 || second.ID != 8 {
				t.Fatal(first, second, err)
			}
		default:
			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatal(cut, err)
			}
		}
	}
	var dst sent
	if err := gob.NewDecoder(bytes.NewReader(data[boundary:])).Decode(&dst); err == nil {
		t.Fatal("second chunk unexpectedly self-describing")
	}
}

func TestEOFAndPointer(t *testing.T) {
	n := 7
	data := encode(t, &n)
	d := gob.NewDecoder(bytes.NewReader(data))
	var dst int
	if err := d.Decode(&dst); err != nil || dst != 7 {
		t.Fatal(dst, err)
	}
	if err := d.Decode(&dst); !errors.Is(err, io.EOF) || dst != 7 {
		t.Fatal(dst, err)
	}
}

func TestNilForms(t *testing.T) {
	if err := gob.NewEncoder(io.Discard).Encode(nil); err == nil {
		t.Fatal("accepted untyped nil")
	}
	defer func() {
		if recover() == nil {
			t.Error("expected typed nil pointer panic")
		}
	}()
	var p *int
	_ = gob.NewEncoder(io.Discard).Encode(p)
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
