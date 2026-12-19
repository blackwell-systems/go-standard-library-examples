package main

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"testing"
)

var sinkErr = errors.New("sink failure")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, sinkErr }

func TestBufferedTokens(t *testing.T) {
	var b bytes.Buffer
	e := xml.NewEncoder(&b)
	s := xml.StartElement{Name: xml.Name{Local: "r"}}
	if err := e.EncodeToken(s); err != nil {
		t.Fatal(err)
	}
	if err := e.EncodeToken(s.End()); err != nil {
		t.Fatal(err)
	}
	if b.Len() != 0 {
		t.Fatal("unexpected early write")
	}
	if err := e.Flush(); err != nil || b.String() != "<r></r>" {
		t.Fatal(b.String(), err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if err := e.EncodeToken(s); err == nil {
		t.Fatal("write after close")
	}
}

func TestEncodeElementFlush(t *testing.T) {
	var b bytes.Buffer
	e := xml.NewEncoder(&b)
	s := xml.StartElement{Name: xml.Name{Local: "r"}}
	if err := e.EncodeElement("value", s); err != nil || b.String() != "<r>value</r>" {
		t.Fatal(b.String(), err)
	}
}

func TestCloseFailures(t *testing.T) {
	s := xml.StartElement{Name: xml.Name{Local: "r"}}
	var b bytes.Buffer
	e := xml.NewEncoder(&b)
	if err := e.EncodeToken(s); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err == nil || b.String() != "<r>" {
		t.Fatal(b.String(), err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	e = xml.NewEncoder(failingWriter{})
	if err := e.EncodeToken(s); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); !errors.Is(err, sinkErr) {
		t.Fatal(err)
	}
	if err := writeElement(failingWriter{}, "x"); !errors.Is(err, sinkErr) {
		t.Fatal(err)
	}
	e = xml.NewEncoder(&b)
	if err := e.EncodeToken(s); err != nil {
		t.Fatal(err)
	}
	if err := e.EncodeToken(xml.EndElement{Name: xml.Name{Local: "x"}}); err == nil {
		t.Fatal("accepted mismatched end")
	}
}

type closeObserver struct {
	bytes.Buffer
	closed bool
}

func (w *closeObserver) Close() error {
	w.closed = true
	return nil
}

func TestWriterOwnership(t *testing.T) {
	var w closeObserver
	if err := writeElement(&w, "x"); err != nil || w.closed {
		t.Fatal(w.closed, err)
	}
	for _, size := range []int{64, 4096} {
		var b bytes.Buffer
		outer := bufio.NewWriterSize(&b, size)
		if err := writeElement(outer, "x"); err != nil {
			t.Fatal(err)
		}
		if size == 64 && b.Len() != 0 || size == 4096 && b.String() != "<note>x</note>" {
			t.Fatal(size, b.String())
		}
		if err := outer.Flush(); err != nil || b.String() != "<note>x</note>" {
			t.Fatal(size, b.String(), err)
		}
	}
}

func TestEscapeText(t *testing.T) {
	var b bytes.Buffer
	if err := xml.EscapeText(&b, []byte("a < b & c")); err != nil || b.String() != "a &lt; b &amp; c" {
		t.Fatal(b.String(), err)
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

func TestHeaderAndIndent(t *testing.T) {
	var b bytes.Buffer
	if _, err := b.WriteString(xml.Header); err != nil {
		t.Fatal(err)
	}
	e := xml.NewEncoder(&b)
	e.Indent("", "  ")
	v := struct {
		XMLName xml.Name `xml:"r"`
		Child   string   `xml:"x"`
	}{Child: "value"}
	if err := e.Encode(v); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	want := xml.Header + "<r>\n  <x>value</x>\n</r>"
	if b.String() != want {
		t.Fatal(b.String())
	}
	var got string
	if err := xml.Unmarshal(b.Bytes(), &struct {
		Child *string `xml:"x"`
	}{Child: &got}); err != nil || got != "value" {
		t.Fatal(got, err)
	}
}
