package main

import (
	"bytes"
	"encoding/csv"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestRecordOwnership(t *testing.T) {
	for _, reuse := range []bool{false, true} {
		r := csv.NewReader(strings.NewReader("a,1\nb,2\n"))
		r.ReuseRecord = reuse
		first, err := r.Read()
		if err != nil {
			t.Fatal(err)
		}
		saved := slices.Clone(first)
		value := first[0]
		second, err := r.Read()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(saved, []string{"a", "1"}) || value != "a" {
			t.Fatal(saved, value)
		}
		if reuse {
			// Pinned implementation observation, not a promise of aliasing.
			if &first[0] != &second[0] || first[0] != "b" {
				t.Fatal(first, second)
			}
		} else if first[0] != "a" || &first[0] == &second[0] {
			t.Fatal(first, second)
		}
	}
}

func TestRetain(t *testing.T) {
	r := csv.NewReader(strings.NewReader("a,1\nb,2\n"))
	r.ReuseRecord = true
	saved, err := retainRecord(r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Read(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved, []string{"a", "1"}) {
		t.Fatal(saved)
	}
}

func TestReadAhead(t *testing.T) {
	source := strings.NewReader("a,1\nb,2\n")
	r := csv.NewReader(source)
	if _, err := r.Read(); err != nil {
		t.Fatal(err)
	}
	if r.InputOffset() != 4 || source.Len() != 0 {
		t.Fatal(r.InputOffset(), source.Len())
	}
	if row, err := r.Read(); err != nil || row[0] != "b" {
		t.Fatal(row, err)
	}
}

func TestLargeLogicalRecord(t *testing.T) {
	value := strings.Repeat("x\n", 4096)
	r := csv.NewReader(strings.NewReader("\"" + value + "\"\n"))
	row, err := r.Read()
	if err != nil || len(row) != 1 || row[0] != value {
		t.Fatal(len(row), err)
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
