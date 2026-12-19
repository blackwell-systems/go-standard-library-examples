package main

import (
	"bytes"
	"os"
	"testing"
	"text/tabwriter"
)

func TestWidthAndEscape(t *testing.T) {
	escaped := string([]byte{tabwriter.Escape}) + "a\tb" +
		string([]byte{tabwriter.Escape}) + "\tX\nlong\tY\n"
	for _, tc := range []struct {
		input string
		flags uint
		want  string
	}{
		{"界\tX\ne\u0301\tY\n", 0, "界  X\ne\u0301 Y\n"},
		{escaped, tabwriter.StripEscape, "a\tb  X\nlong Y\n"},
		{escaped, 0, "\xffa\tb\xff  X\nlong Y\n"},
		{"<b>x</b>&amp;\tX\nabc\tY\n", tabwriter.FilterHTML,
			"<b>x</b>&amp;  X\nabc Y\n"},
		{"\xffabc", tabwriter.StripEscape, "abc"},
	} {
		got, err := rendered(tc.input, tc.flags)
		if err != nil || got != tc.want {
			t.Fatalf("got %q (%v), want %q", got, err, tc.want)
		}
		var b bytes.Buffer
		tw := tabwriter.NewWriter(&b, 0, 4, 1, ' ', tc.flags)
		// Every byte is a separate write, including UTF-8 and delimiters.
		for _, ch := range []byte(tc.input) {
			if n, err := tw.Write([]byte{ch}); err != nil || n != 1 {
				t.Fatal(n, err)
			}
		}
		if err := tw.Flush(); err != nil || b.String() != tc.want {
			t.Fatalf("fragmented got %q (%v), want %q", b.String(), err, tc.want)
		}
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
