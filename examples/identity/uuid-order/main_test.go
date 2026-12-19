package main

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
	"uuid"
)

func TestByteOrder(t *testing.T) {
	a := uuid.MustParse("00000000-00ff-7000-8000-000000000000")
	b := uuid.MustParse("00000000-0100-7000-8000-000000000000")
	ids := []uuid.UUID{uuid.Max(), b, a, uuid.Nil()}
	slices.SortFunc(ids, uuid.UUID.Compare)
	want := []uuid.UUID{uuid.Nil(), a, b, uuid.Max()}
	if !slices.Equal(ids, want) {
		t.Fatal(ids)
	}
	for _, x := range ids {
		for _, y := range ids {
			if x.Compare(y) != bytes.Compare(x[:], y[:]) ||
				x.Compare(y) != strings.Compare(x.String(), y.String()) {
				t.Fatal(x, y)
			}
		}
	}
}

func TestDuplicatePreservesRecord(t *testing.T) {
	a := uuid.MustParse("919108f7-52d1-4320-9bac-f847db4148a8")
	alias := uuid.MustParse("919108F752D143209BACF847DB4148A8")
	r := make(records)
	if !r.insert(a, "original") || r.insert(alias, "new") {
		t.Fatal("duplicate policy")
	}
	if len(r) != 1 || r[a] != "original" {
		t.Fatal(r)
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
