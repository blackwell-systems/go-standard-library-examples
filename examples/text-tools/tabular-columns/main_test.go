package main

import (
	"bytes"
	"io"
	"os"
	"testing"
	"text/tabwriter"
)

func format(w io.Writer, input string, flags uint) error {
	tw := tabwriter.NewWriter(w, 0, 4, 1, ' ', flags)
	if _, err := io.WriteString(tw, input); err != nil {
		return err
	}
	return tw.Flush()
}

func TestColumnBlocks(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		flags uint
		want  string
	}{
		{"ragged", "a\tx\tend\nlong\tyy\tz\nplain\nb\tq\n", 0,
			"a    x  end\nlong yy z\nplain\nb q\n"},
		{"soft", "a\v\vX\nb\v\vY\n",
			tabwriter.DiscardEmptyColumns | tabwriter.Debug, "a ||X\nb ||Y\n"},
		{"hard", "a\v\tX\nb\v\tY\n",
			tabwriter.DiscardEmptyColumns | tabwriter.Debug, "a | |X\nb | |Y\n"},
		{"formfeed", "a\tX\nlong\tY\fbb\tZ\n", 0, "a    X\nlong Y\nbb Z\n"},
		{"unterminated", "a\tX\nlong\tY", 0, "a    X\nlong Y"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer
			if err := format(&b, tc.input, tc.flags); err != nil {
				t.Fatal(err)
			}
			if b.String() != tc.want {
				t.Fatalf("got %q want %q", b.String(), tc.want)
			}
		})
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
