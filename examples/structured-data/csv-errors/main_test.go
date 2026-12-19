package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestPosition(t *testing.T) {
	const input = "é,\"x\ny\",z\r\n"
	r := csv.NewReader(strings.NewReader(input))
	row, err := r.Read()
	if err != nil || !reflect.DeepEqual(row, []string{"é", "x\ny", "z"}) {
		t.Fatal(row, err)
	}
	for i, want := range [][2]int{{1, 1}, {1, 4}, {2, 4}} {
		line, col := r.FieldPos(i)
		if [2]int{line, col} != want {
			t.Fatal(i, line, col)
		}
	}
	if r.InputOffset() != int64(len(input)) {
		t.Fatal(r.InputOffset())
	}
}

func TestFieldPositionPanic(t *testing.T) {
	r := csv.NewReader(strings.NewReader("a\n"))
	if _, err := r.Read(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected out-of-range panic")
		}
	}()
	r.FieldPos(1)
}

func TestReadErrors(t *testing.T) {
	for _, tc := range []struct {
		input string
		count int
		want  []string
		err   error
	}{
		{"a,b\n", 3, []string{"a", "b"}, csv.ErrFieldCount},
		{"a,\"bad\"x\n", 2, []string{"a"}, csv.ErrQuote},
		{"a,b\"c\n", 2, []string{"a"}, csv.ErrBareQuote},
	} {
		r := csv.NewReader(strings.NewReader(tc.input))
		r.FieldsPerRecord = tc.count
		row, err := r.Read()
		var pe *csv.ParseError
		if !errors.Is(err, tc.err) || !errors.As(err, &pe) ||
			!reflect.DeepEqual(row, tc.want) {
			t.Fatal(tc.input, row, err)
		}
		if pe.StartLine != 1 || pe.Line != 1 || pe.Column < 1 || pe.Err != tc.err {
			t.Fatal(pe)
		}
	}
}

func TestCompletion(t *testing.T) {
	r := csv.NewReader(strings.NewReader("a,b\nc,d\n"))
	if _, err := r.Read(); err != nil {
		t.Fatal(err)
	}
	rows, err := r.ReadAll()
	if err != nil || !reflect.DeepEqual(rows, [][]string{{"c", "d"}}) {
		t.Fatal(rows, err)
	}
	if row, err := r.Read(); row != nil || err != io.EOF {
		t.Fatal(row, err)
	}
	r = csv.NewReader(strings.NewReader("a,b\nc\n"))
	if rows, err := r.ReadAll(); rows != nil || !errors.Is(err, csv.ErrFieldCount) {
		t.Fatal(rows, err)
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
