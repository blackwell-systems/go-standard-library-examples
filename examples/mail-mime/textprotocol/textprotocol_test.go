package textprotocol

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net/textproto"
	"strings"
	"testing"
)

func TestHeaderAndBodyBoundary(t *testing.T) {
	const input = "x-tag: oak\r\nX-TAG: elm\r\nX-Long: first\r\n second\r\n\r\nbody"
	r := textproto.NewReader(bufio.NewReader(strings.NewReader(input)))
	h, err := r.ReadMIMEHeader()
	if err != nil || h.Get("x-tag") != "oak" || len(h.Values("X-Tag")) != 2 || h.Get("X-Long") != "first second" {
		t.Fatal(h, err)
	}
	h.Values("X-Tag")[0] = "changed"
	if h.Get("X-Tag") != "changed" {
		t.Fatal(h)
	}
	b, err := io.ReadAll(r.R)
	if err != nil || string(b) != "body" {
		t.Fatal(string(b), err)
	}
}

func TestCodeFamilies(t *testing.T) {
	// tag::response-code[]
	r := textproto.NewReader(bufio.NewReader(strings.NewReader(
		"550-denied\r\n550 unavailable\r\n250 next\r\n")))
	code, msg, err := r.ReadResponse(25)
	var reply *textproto.Error
	if code != 550 || msg != "denied\nunavailable" ||
		!errors.As(err, &reply) || reply.Code != 550 {
		t.Fatal(code, msg, err)
	}
	// end::response-code[]
	code, msg, err = r.ReadCodeLine(250)
	if err != nil || code != 250 || msg != "next" {
		t.Fatal(code, msg, err)
	}
}

func TestDotFrame(t *testing.T) {
	var b bytes.Buffer
	w := textproto.NewWriter(bufio.NewWriter(&b))
	// tag::dot-frame[]
	d := w.DotWriter()
	if _, err := io.WriteString(d, ".oak\nend\n"); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); got != "..oak\r\nend\r\n.\r\n" {
		t.Fatal(got)
	}
	// end::dot-frame[]
	b.WriteString("250 next\r\n")
	r := textproto.NewReader(bufio.NewReader(&b))
	got, err := io.ReadAll(r.DotReader())
	if err != nil || string(got) != ".oak\nend\n" {
		t.Fatal(string(got), err)
	}
	if code, _, err := r.ReadCodeLine(250); err != nil || code != 250 {
		t.Fatal(code, err)
	}
}

func TestTruncatedDotFrame(t *testing.T) {
	r := textproto.NewReader(bufio.NewReader(strings.NewReader("oak\r\n")))
	b, err := io.ReadAll(r.DotReader())
	if string(b) != "oak\n" || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(string(b), err)
	}
}
