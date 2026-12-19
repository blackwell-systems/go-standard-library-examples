package main

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestFragments(t *testing.T) {
	r := bufio.NewReaderSize(strings.NewReader(input), 16)
	p, err := r.ReadSlice('\n')
	if len(p) != 16 || err != bufio.ErrBufferFull {
		t.Fatal(len(p), err)
	}
	saved := bytes.Clone(p)
	p, err = r.ReadSlice('\n')
	if string(p) != "q\n" || err != nil {
		t.Fatal(string(p), err)
	}
	if string(saved) != "abcdefghijklmnop" {
		t.Fatal(string(saved))
	}
	p, err = r.ReadSlice('\n')
	if string(p) != "last" || err != io.EOF {
		t.Fatal(string(p), err)
	}
}

func TestReadBytesRetention(t *testing.T) {
	r := bufio.NewReaderSize(strings.NewReader(input), 16)
	p, err := r.ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	if tail, err := r.ReadString('\n'); tail != "last" || err != io.EOF {
		t.Fatal(tail, err)
	}
	if string(p) != "abcdefghijklmnopq\n" {
		t.Fatal(string(p))
	}
}

func TestLineBoundary(t *testing.T) {
	r := bufio.NewReaderSize(strings.NewReader("abcdefghijklmno\r\n\nlast"), 16)
	for _, tc := range []struct {
		want   string
		prefix bool
	}{{"abcdefghijklmno", true}, {"", false}, {"", false}, {"last", false}} {
		p, prefix, err := r.ReadLine()
		if string(p) != tc.want || prefix != tc.prefix || err != nil {
			t.Fatal(string(p), prefix, err)
		}
	}
	if _, _, err := r.ReadLine(); err != io.EOF {
		t.Fatal(err)
	}
}
