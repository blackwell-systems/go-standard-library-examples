package main

import (
	"bytes"
	"context"
	"io"
	"math"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "book-retention-large" {
		for i := 0; i < 32; i++ {
			if _, err := io.WriteString(os.Stdout, strings.Repeat("o", 4096)); err != nil {
				os.Exit(1)
			}
			if _, err := io.WriteString(os.Stderr, strings.Repeat("e", 4096)); err != nil {
				os.Exit(1)
			}
		}
		os.Exit(0)
	}
	if len(os.Args) == 2 && os.Args[1] == helper {
		if err := child(os.Stdout, os.Stderr); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestRetention(t *testing.T) {
	for _, tc := range []struct {
		cap     int
		want    string
		dropped uint64
	}{{0, "", 6}, {3, "abc", 3}, {6, "abcdef", 0}, {9, "abcdef", 0}} {
		p := &prefix{data: make([]byte, 0, tc.cap)}
		for _, s := range []string{"ab", "", "cdef"} {
			n, err := p.Write([]byte(s))
			if n != len(s) || err != nil {
				t.Fatalf("n=%d err=%v", n, err)
			}
		}
		if string(p.data) != tc.want || p.dropped != tc.dropped || cap(p.data) != tc.cap {
			t.Fatalf("cap=%d got=%q dropped=%d", tc.cap, p.data, p.dropped)
		}
	}
}

func TestCopy(t *testing.T) {
	p := &prefix{data: make([]byte, 0, 3)}
	n, err := io.Copy(p, strings.NewReader("abcdef"))
	if err != nil || n != 6 || string(p.data) != "abc" || p.dropped != 3 {
		t.Fatalf("n=%d data=%q dropped=%d err=%v", n, p.data, p.dropped, err)
	}
}

func TestOwnership(t *testing.T) {
	p := &prefix{data: make([]byte, 0, 3)}
	input := []byte("abc")
	if _, err := p.Write(input); err != nil {
		t.Fatal(err)
	}
	input[0] = 'z'
	if string(p.data) != "abc" {
		t.Fatal("retained caller storage")
	}
}

func TestOverflow(t *testing.T) {
	p := &prefix{data: make([]byte, 0, 1), dropped: math.MaxUint64}
	if n, err := p.Write([]byte("ab")); n != 0 || err == nil || len(p.data) != 0 || p.dropped != math.MaxUint64 {
		t.Fatalf("n=%d p=%+v err=%v", n, p, err)
	}
}

func newCommand(t *testing.T) *exec.Cmd {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return exec.CommandContext(ctx, program, helper)
}

func TestCapture(t *testing.T) {
	out, diag, err := capture(newCommand(t), 4, 2)
	if err != nil || string(out.data) != "abcd" || out.dropped != 4 || string(diag.data) != "no" || diag.dropped != 4 {
		t.Fatalf("out=%+v diag=%+v err=%v", out, diag, err)
	}
}

func TestLargeCapture(t *testing.T) {
	cmd := newCommand(t)
	cmd.Args[1] = "book-retention-large"
	out, diag, err := capture(cmd, 3, 0)
	if err != nil || string(out.data) != "ooo" || out.dropped != 131069 || len(diag.data) != 0 || diag.dropped != 131072 {
		t.Fatalf("out=%+v diag=%+v err=%v", out, diag, err)
	}
}

func TestNegative(t *testing.T) {
	cmd := newCommand(t)
	out, diag, err := capture(cmd, -1, 0)
	if err == nil || out != nil || diag != nil || cmd.Process != nil {
		t.Fatal("negative capacity accepted")
	}
}

func TestGolden(t *testing.T) {
	var out bytes.Buffer
	if err := run(&out); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("got %q want %q", out.Bytes(), want)
	}
}
