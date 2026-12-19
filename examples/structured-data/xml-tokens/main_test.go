package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestNamespaceScope(t *testing.T) {
	d := xml.NewDecoder(strings.NewReader(
		"<r xmlns=\"a\" xmlns:p=\"b\" id=\"7\" p:id=\"8\">" +
			"<p:x xmlns:p=\"c\"/><p:y/></r>"))
	var names []xml.Name
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if s, ok := tok.(xml.StartElement); ok {
			names = append(names, s.Name)
			if s.Name.Local == "r" {
				if len(s.Attr) != 4 ||
					s.Attr[2].Name != (xml.Name{Local: "id"}) ||
					s.Attr[3].Name != (xml.Name{Space: "b", Local: "id"}) {
					t.Fatal(s.Attr)
				}
			}
		}
	}
	want := []xml.Name{{Space: "a", Local: "r"},
		{Space: "c", Local: "x"}, {Space: "b", Local: "y"}}
	if !reflect.DeepEqual(names, want) {
		t.Fatal(names)
	}
}

func TestBorrowedCopyAndPosition(t *testing.T) {
	d := xml.NewDecoder(strings.NewReader("<r>é<x/>next</r>"))
	if _, err := d.Token(); err != nil {
		t.Fatal(err)
	}
	tok, err := d.Token()
	if err != nil {
		t.Fatal(err)
	}
	saved := xml.CopyToken(tok)
	line, col := d.InputPos()
	if d.InputOffset() != 5 || line != 1 || col != 6 {
		t.Fatal(d.InputOffset(), line, col)
	}
	for {
		_, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if string(saved.(xml.CharData)) != "é" {
		t.Fatal(saved)
	}
}

func TestSkipAndDecode(t *testing.T) {
	d := xml.NewDecoder(strings.NewReader(
		"<r><skip><x/></skip><item>7</item></r>"))
	if _, err := d.Token(); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Token(); err != nil {
		t.Fatal(err)
	}
	if err := d.Skip(); err != nil {
		t.Fatal(err)
	}
	tok, err := d.Token()
	if err != nil {
		t.Fatal(err)
	}
	start := tok.(xml.StartElement)
	var n int
	if err := d.DecodeElement(&n, &start); err != nil || n != 7 {
		t.Fatal(n, err)
	}
}

func TestRawAndStrict(t *testing.T) {
	d := xml.NewDecoder(strings.NewReader("<p:r xmlns:p=\"urn:p\"></x>"))
	tok, err := d.RawToken()
	if err != nil || tok.(xml.StartElement).Name.Space != "p" {
		t.Fatal(tok, err)
	}
	if _, err := d.RawToken(); err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{"<r></x>", "<r>"} {
		d = xml.NewDecoder(strings.NewReader(src))
		if _, err := d.Token(); err != nil {
			t.Fatal(err)
		}
		_, err := d.Token()
		var syntax *xml.SyntaxError
		if !errors.As(err, &syntax) {
			t.Fatal(src, err)
		}
	}
	d = xml.NewDecoder(strings.NewReader("<p:r/>"))
	tok, err = d.Token()
	if err != nil || tok.(xml.StartElement).Name.Space != "p" {
		t.Fatal(tok, err)
	}
}

func TestEntityAndCharset(t *testing.T) {
	d := xml.NewDecoder(strings.NewReader("<r>&amp;&unit;</r>"))
	d.Entity = map[string]string{"unit": "kg"}
	var s string
	if err := d.Decode(&s); err != nil || s != "&kg" {
		t.Fatal(s, err)
	}
	for _, strict := range []bool{true, false} {
		d = xml.NewDecoder(strings.NewReader("<r>&unknown;</r>"))
		d.Strict = strict
		err := d.Decode(&s)
		if strict && err == nil || !strict && (err != nil || s != "&unknown;") {
			t.Fatal(strict, s, err)
		}
	}
	src := "<?xml version=\"1.0\" encoding=\"demo\"?><r>ok</r>"
	d = xml.NewDecoder(strings.NewReader(src))
	if err := d.Decode(&s); err == nil {
		t.Fatal("accepted unknown encoding without converter")
	}
	d = xml.NewDecoder(strings.NewReader(src))
	var called string
	d.CharsetReader = func(label string, r io.Reader) (io.Reader, error) {
		called = label
		return r, nil
	}
	if err := d.Decode(&s); err != nil || s != "ok" || called != "demo" {
		t.Fatal(s, called, err)
	}
}

func TestDefaultSpace(t *testing.T) {
	d := xml.NewDecoder(strings.NewReader("<r><x xmlns=\"\"/></r>"))
	d.DefaultSpace = "urn:default"
	tok, err := d.Token()
	if err != nil || tok.(xml.StartElement).Name.Space != "urn:default" {
		t.Fatal(tok, err)
	}
	tok, err = d.Token()
	if err != nil || tok.(xml.StartElement).Name.Space != "" {
		t.Fatal(tok, err)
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

type countedReader struct {
	r io.Reader
	n int
}

func (r *countedReader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	r.n += n
	return n, err
}

func TestReadAhead(t *testing.T) {
	const src = "<r><x/>tail</r>"
	r := &countedReader{r: strings.NewReader(src)}
	d := xml.NewDecoder(r)
	tok, err := d.Token()
	if err != nil {
		t.Fatal(err)
	}
	if tok.(xml.StartElement).Name.Local != "r" || d.InputOffset() != 3 {
		t.Fatal(tok, d.InputOffset())
	}
	// The precise read-ahead is an observation of the pinned wrapper.
	if r.n != len(src) || int64(r.n) <= d.InputOffset() {
		t.Fatal(r.n, d.InputOffset())
	}
}

func TestMixedTokenSequence(t *testing.T) {
	d := xml.NewDecoder(strings.NewReader("<r>a<x/>b<!--c--></r>"))
	want := []xml.Token{
		xml.StartElement{Name: xml.Name{Local: "r"}},
		xml.CharData("a"),
		xml.StartElement{Name: xml.Name{Local: "x"}},
		xml.EndElement{Name: xml.Name{Local: "x"}},
		xml.CharData("b"),
		xml.Comment("c"),
		xml.EndElement{Name: xml.Name{Local: "r"}},
	}
	for i, expected := range want {
		got, err := d.Token()
		if err != nil {
			t.Fatal(i, err)
		}
		if start, ok := expected.(xml.StartElement); ok {
			actual, ok := got.(xml.StartElement)
			if !ok || actual.Name != start.Name ||
				!slices.Equal(actual.Attr, start.Attr) {
				t.Fatal(i, got, expected)
			}
		} else if !reflect.DeepEqual(got, expected) {
			t.Fatal(i, got, expected)
		}
	}
	if tok, err := d.Token(); tok != nil || err != io.EOF {
		t.Fatal(tok, err)
	}
}
