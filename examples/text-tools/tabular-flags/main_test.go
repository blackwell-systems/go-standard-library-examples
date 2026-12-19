package main

import (
	"bytes"
	"io"
	"os"
	"testing"
	"text/tabwriter"
)

func TestAlignment(t *testing.T) {
	for _, tc := range []struct {
		input string
		min   int
		pad   byte
		flags uint
		want  string
	}{
		{"a\tX\nlong\tY\n", 6, '.', tabwriter.AlignRight | tabwriter.Debug,
			".....a|X\n..long|Y\n"},
		{"a\tX\nlong\tY\n", 0, '\t', tabwriter.AlignRight | tabwriter.Debug,
			"a\t\t|X\nlong\t|Y\n"},
		{"\t\tx\tZ\n\t\tlong\tY\n", 4, ' ', tabwriter.TabIndent | tabwriter.Debug,
			"\t|\t|x    |Z\n\t|\t|long |Y\n"},
	} {
		got, err := aligned(tc.input, tc.min, tc.pad, tc.flags)
		if err != nil || got != tc.want {
			t.Fatalf("got %q (%v), want %q", got, err, tc.want)
		}
	}
}

func TestNegativeInitialization(t *testing.T) {
	for i := range 3 {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("negative parameter %d did not panic", i)
				}
			}()
			args := [3]int{0, 4, 1}
			args[i] = -1
			tabwriter.NewWriter(io.Discard, args[0], args[1], args[2], ' ', 0)
		}()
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
