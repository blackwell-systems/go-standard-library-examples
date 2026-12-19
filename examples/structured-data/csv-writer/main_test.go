package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestFlushFailure(t *testing.T) {
	w := csv.NewWriter(failedWriter{})
	if err := w.Write([]string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	w.Flush()
	if !errors.Is(w.Error(), io.ErrClosedPipe) {
		t.Fatal(w.Error())
	}
	if err := csv.NewWriter(failedWriter{}).WriteAll([][]string{{"a"}}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := writeRecords(failedWriter{}, [][]string{{"a"}}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestDownstreamBuffers(t *testing.T) {
	for _, size := range []int{16, 4096} {
		var dst bytes.Buffer
		outer := bufio.NewWriterSize(&dst, size)
		if err := writeRecords(outer, [][]string{{"a", "b"}}); err != nil {
			t.Fatal(err)
		}
		// A sufficiently large existing bufio.Writer is reused in Go 1.27.4.
		if size == 16 && dst.Len() != 0 || size == 4096 && dst.String() != "a,b\n" {
			t.Fatal(size, dst.String())
		}
		if err := outer.Flush(); err != nil || dst.String() != "a,b\n" {
			t.Fatal(size, dst.String(), err)
		}
	}
}

func TestWriterDialect(t *testing.T) {
	for _, crlf := range []bool{false, true} {
		var b bytes.Buffer
		w := csv.NewWriter(&b)
		w.Comma = ';'
		w.UseCRLF = crlf
		row := []string{"a;b", "x\ny", "a\"b"}
		if err := w.WriteAll([][]string{row}); err != nil {
			t.Fatal(err)
		}
		want := "\"a;b\";\"x\ny\";\"a\"\"b\"\n"
		if crlf {
			want = strings.ReplaceAll(want, "\n", "\r\n")
		}
		if b.String() != want {
			t.Fatal(b.String())
		}
		r := csv.NewReader(&b)
		r.Comma = ';'
		got, err := r.Read()
		if err != nil || !reflect.DeepEqual(got, row) {
			t.Fatal(got, err)
		}
	}
}

func TestEmptyAndSpecialFields(t *testing.T) {
	for _, row := range [][]string{nil, {""}} {
		var b bytes.Buffer
		if err := csv.NewWriter(&b).WriteAll([][]string{row}); err != nil || b.String() != "\n" {
			t.Fatal(b.String(), err)
		}
		if got, err := csv.NewReader(&b).Read(); got != nil || err != io.EOF {
			t.Fatal(got, err)
		}
	}
	var b bytes.Buffer
	if err := csv.NewWriter(&b).WriteAll([][]string{{"\\."}}); err != nil || b.String() != "\"\\.\"\n" {
		t.Fatal(b.String(), err)
	}
	if row, err := csv.NewReader(&b).Read(); err != nil || !reflect.DeepEqual(row, []string{"\\."}) {
		t.Fatal(row, err)
	}
}

func TestBareCarriageReturn(t *testing.T) {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.UseCRLF = true
	if err := w.WriteAll([][]string{{"a\rb"}}); err != nil || b.String() != "\"ab\"\r\n" {
		t.Fatal(b.String(), err)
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
