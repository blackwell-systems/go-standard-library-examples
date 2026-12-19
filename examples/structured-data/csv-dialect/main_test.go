package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestDialect(t *testing.T) {
	got, err := readTable(strings.NewReader(input))
	want := [][]string{{"id", "note"}, {"7", "north;\n\"gate\""}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
}

func TestFieldCounts(t *testing.T) {
	for _, n := range []int{0, 2, -1} {
		r := csv.NewReader(strings.NewReader("a,b\nc\n"))
		r.FieldsPerRecord = n
		if _, err := r.Read(); err != nil {
			t.Fatal(n, err)
		}
		row, err := r.Read()
		if !reflect.DeepEqual(row, []string{"c"}) {
			t.Fatal(n, row)
		}
		if n < 0 && err != nil || n >= 0 && !errors.Is(err, csv.ErrFieldCount) {
			t.Fatal(n, err)
		}
	}
}

func TestSpacesAndComments(t *testing.T) {
	r := csv.NewReader(strings.NewReader("#skip\n\n  \n #keep\n"))
	r.Comment = '#'
	got, err := r.ReadAll()
	if err != nil || !reflect.DeepEqual(got, [][]string{{"  "}, {" #keep"}}) {
		t.Fatal(got, err)
	}
	r = csv.NewReader(strings.NewReader(" a,  b \n"))
	r.TrimLeadingSpace = true
	got, err = r.ReadAll()
	if err != nil || !reflect.DeepEqual(got, [][]string{{"a", "b "}}) {
		t.Fatal(got, err)
	}
}

func TestQuotePolicy(t *testing.T) {
	for _, lazy := range []bool{false, true} {
		r := csv.NewReader(strings.NewReader("a\"b,c\n"))
		r.LazyQuotes = lazy
		row, err := r.Read()
		if lazy {
			if err != nil || !reflect.DeepEqual(row, []string{"a\"b", "c"}) {
				t.Fatal(row, err)
			}
		} else if !errors.Is(err, csv.ErrBareQuote) {
			t.Fatal(err)
		}
	}
}

func TestDelimiter(t *testing.T) {
	r := csv.NewReader(strings.NewReader("a界\"b界c\"\n"))
	r.Comma = '界'
	row, err := r.Read()
	if err != nil || !reflect.DeepEqual(row, []string{"a", "b界c"}) {
		t.Fatal(row, err)
	}
	for _, delim := range []rune{0, '"', '\n', '\r', '�'} {
		r = csv.NewReader(strings.NewReader("a,b"))
		r.Comma = delim
		if _, err := r.Read(); err == nil {
			t.Fatal(delim)
		}
	}
	r = csv.NewReader(strings.NewReader("a,b"))
	r.Comment = ','
	if _, err := r.Read(); err == nil {
		t.Fatal("accepted identical delimiters")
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
