package headerstate

import (
	"bufio"
	"errors"
	"net/textproto"
	"strings"
	"testing"
)

func TestOwnedLineBytes(t *testing.T) {
	r := textproto.NewReader(bufio.NewReaderSize(strings.NewReader(
		"oak\r\nfirst\r\n\tsecond\r\nnext\r\n"+strings.Repeat("x", 80)+"\r\n"), 16))
	first, err := r.ReadLineBytes()
	if err != nil {
		t.Fatal(err)
	}
	continued, err := r.ReadContinuedLineBytes()
	if err != nil {
		t.Fatal(err)
	}
	if next, err := r.ReadLine(); err != nil || next != "next" {
		t.Fatalf("next=%q err=%v", next, err)
	}
	long, err := r.ReadLine()
	if err != nil || len(long) != 80 {
		t.Fatalf("long=%q err=%v", long, err)
	}
	if string(first) != "oak" || string(continued) != "first second" {
		t.Fatalf("first=%q continued=%q", first, continued)
	}
}

func TestPartialHeader(t *testing.T) {
	// tag::partial-header[]
	r := textproto.NewReader(bufio.NewReader(strings.NewReader(
		"X-Tag: oak\r\ninvalid line\r\n\r\nbody")))
	h, err := r.ReadMIMEHeader()
	var protocol textproto.ProtocolError
	if !errors.As(err, &protocol) || h.Get("X-Tag") != "oak" {
		t.Fatalf("header=%v error=%v", h, err)
	}
	// end::partial-header[]
}

func TestDirectMapKeys(t *testing.T) {
	// tag::direct-map[]
	h := textproto.MIMEHeader{"x-tag": {"raw"}}
	h.Add("x-tag", "canonical")
	if h.Get("x-tag") != "canonical" || h["x-tag"][0] != "raw" {
		t.Fatal(h)
	}
	h.Del("X-TAG")
	if h.Get("x-tag") != "" || h["x-tag"][0] != "raw" {
		t.Fatal(h)
	}
	// end::direct-map[]
}
