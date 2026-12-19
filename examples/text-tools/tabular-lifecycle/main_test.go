package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"text/tabwriter"
)

// shortSink deliberately violates Writer's error-on-short-write contract.
// It makes the filter's defensive conversion observable.
type shortSink struct {
	bytes.Buffer
}

func (s *shortSink) Write(p []byte) (int, error) {
	if len(p) > 3 {
		p = p[:3]
	}
	return s.Buffer.Write(p)
}

func TestWriteFailureObservation(t *testing.T) {
	var out shortSink
	tw := tabwriter.NewWriter(&out, 0, 4, 1, ' ', 0)
	if _, err := io.WriteString(tw, "abcdef\n"); !errors.Is(err, io.ErrShortWrite) ||
		out.String() != "abc" {
		t.Fatal(err, out.String())
	}
	// F55-1: isolated pinned misuse probe, not a recovery strategy.
	if err := tw.Flush(); !errors.Is(err, io.ErrShortWrite) ||
		out.String() != "abcabc" {
		t.Fatal(err, out.String())
	}
}

func TestFlushFailureObservation(t *testing.T) {
	var out shortSink
	tw := tabwriter.NewWriter(&out, 0, 4, 1, ' ', 0)
	if _, err := io.WriteString(tw, "abcdef\tX\n"); err != nil ||
		out.Len() != 0 {
		t.Fatal(err, out.String())
	}
	if err := tw.Flush(); !errors.Is(err, io.ErrShortWrite) ||
		out.String() != "abc" {
		t.Fatal(err, out.String())
	}
	// F55-1: inspect state reset in the pinned implementation only.
	out.Reset()
	if _, err := io.WriteString(tw, "new\n"); err != nil {
		t.Fatal(err)
	}
	if err := tw.Flush(); err != nil || out.String() != "new\n" {
		t.Fatal(err, out.String())
	}
}

func TestReportErrorStage(t *testing.T) {
	for _, tc := range []struct {
		row  string
		want string
	}{
		{"abcdef\n", "write report:"},
		{"abcdef\tX\n", "flush report:"},
	} {
		var out shortSink
		err := report(&out, []string{tc.row})
		if !errors.Is(err, io.ErrShortWrite) ||
			!strings.HasPrefix(err.Error(), tc.want) ||
			out.String() != "abc" {
			t.Fatal(err, out.String())
		}
	}
}

func TestFlushStartsNewBlock(t *testing.T) {
	var b bytes.Buffer
	tw := tabwriter.NewWriter(&b, 0, 4, 1, ' ', 0)
	if _, err := io.WriteString(tw, "a\tX\n"); err != nil || b.Len() != 0 {
		t.Fatal(err, b.String())
	}
	if err := tw.Flush(); err != nil || b.String() != "a X\n" {
		t.Fatal(err, b.String())
	}
	if _, err := io.WriteString(tw, "long\tY\n"); err != nil {
		t.Fatal(err)
	}
	if err := tw.Flush(); err != nil || b.String() != "a X\nlong Y\n" {
		t.Fatal(err, b.String())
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
