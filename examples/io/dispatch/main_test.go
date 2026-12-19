package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestDispatch(t *testing.T) {
	for _, tc := range []struct {
		src, dst bool
		route    string
	}{
		{true, true, "WriteTo"},
		{false, true, "ReadFrom"},
		{true, false, "WriteTo"},
		{false, false, "Read/Write"},
	} {
		route, data, err := transfer(tc.src, tc.dst)
		if err != nil || route != tc.route || data != "ABCD" {
			t.Errorf("src=%v dst=%v: %s %q %v", tc.src, tc.dst, route, data, err)
		}
	}
}

func TestCopyNDispatch(t *testing.T) {
	route := ""
	src := source{strings.NewReader("ABCD"), &route}
	dst := destination{new(bytes.Buffer), &route}
	n, err := io.CopyN(dst, src, 2)
	if n != 2 || err != nil || route != "ReadFrom" ||
		dst.String() != "AB" || src.Len() != 2 {
		t.Fatalf("got %d %v %s %q left=%d", n, err, route, dst.String(), src.Len())
	}
}

type countingBuffer struct {
	bytes.Buffer
	n int
}

func (c *countingBuffer) Write(p []byte) (int, error) {
	n, err := c.Buffer.Write(p)
	c.n += n
	return n, err
}

func TestPromotedReadFromBypassesWrite(t *testing.T) {
	var c countingBuffer
	n, err := io.Copy(&c, readerOnly{strings.NewReader("ABCD")})
	if n != 4 || err != nil || c.String() != "ABCD" || c.n != 0 {
		t.Fatalf("promoted path: %d %v %q counted=%d", n, err, c.String(), c.n)
	}
	c.Reset()
	n, err = io.Copy(writerOnly{&c}, readerOnly{strings.NewReader("ABCD")})
	if n != 4 || err != nil || c.String() != "ABCD" || c.n != 4 {
		t.Fatalf("restricted path: %d %v %q counted=%d", n, err, c.String(), c.n)
	}
}
