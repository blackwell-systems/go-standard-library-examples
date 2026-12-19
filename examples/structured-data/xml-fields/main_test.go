package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"strconv"
	"testing"
)

func TestMapping(t *testing.T) {
	r, err := decode([]byte(input))
	if err != nil || r.ID != 7 || r.Label != "north" ||
		r.Note != "open" || r.XMLName.Local != "record" {
		t.Fatal(r, err)
	}
	if _, err := decode([]byte("<wrong/>")); err == nil {
		t.Fatal("accepted wrong root")
	}
}

func TestExistingAndEmpty(t *testing.T) {
	r := record{ID: 9, Note: "retained"}
	if err := xml.Unmarshal([]byte("<record><note/></record>"), &r); err != nil {
		t.Fatal(err)
	}
	if r.ID != 9 || r.Note != "" {
		t.Fatal(r)
	}
	v := struct{ N int }{N: 9}
	if err := xml.Unmarshal([]byte("<r><N/></r>"), &v); err != nil || v.N != 0 {
		t.Fatal(v, err)
	}
}

func TestNumericRange(t *testing.T) {
	type numbers struct {
		First int
		S     int8
		U     uint8
		F     float32
	}
	for _, data := range []string{
		"<r><First>2</First><S>128</S></r>",
		"<r><First>2</First><U>256</U></r>",
		"<r><First>2</First><F>1e40</F></r>",
	} {
		v := numbers{First: 1, S: 7, U: 8, F: 9}
		err := xml.Unmarshal([]byte(data), &v)
		if !errors.Is(err, strconv.ErrRange) ||
			v != (numbers{First: 2, S: 7, U: 8, F: 9}) {
			t.Fatal(data, v, err)
		}
	}
	v := struct {
		N uint8 `xml:"n,attr"`
	}{N: 7}
	err := xml.Unmarshal([]byte("<r n=\"256\"/>"), &v)
	if !errors.Is(err, strconv.ErrRange) || v.N != 7 {
		t.Fatal(v, err)
	}
}

func TestFirstElement(t *testing.T) {
	for _, tail := range []string{"<other/>", "<"} {
		r, err := decode([]byte(input + tail))
		if err != nil || r.ID != 7 {
			t.Fatal(tail, r, err)
		}
	}
}

// tag::conflict[]
type conflictingPaths struct {
	A string `xml:"a"`
	B string `xml:"a>b"`
}

// end::conflict[]

func TestMappingErrors(t *testing.T) {
	var conflict conflictingPaths
	err := xml.Unmarshal([]byte("<r/>"), &conflict)
	var pathErr *xml.TagPathError
	if !errors.As(err, &pathErr) {
		t.Fatal(err)
	}
	_, err = xml.Marshal(map[string]string{"a": "b"})
	var typeErr *xml.UnsupportedTypeError
	if !errors.As(err, &typeErr) {
		t.Fatal(err)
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

func TestAttributeRanges(t *testing.T) {
	type attrs struct {
		First int     `xml:"first,attr"`
		S     int8    `xml:"s,attr"`
		U     uint8   `xml:"u,attr"`
		F     float32 `xml:"f,attr"`
	}
	for _, src := range []string{
		"<r first=\"2\" s=\"128\"/>",
		"<r first=\"2\" u=\"256\"/>",
		"<r first=\"2\" f=\"1e40\"/>",
	} {
		v := attrs{First: 1, S: 7, U: 8, F: 9}
		err := xml.Unmarshal([]byte(src), &v)
		if !errors.Is(err, strconv.ErrRange) ||
			v != (attrs{First: 2, S: 7, U: 8, F: 9}) {
			t.Fatal(src, v, err)
		}
	}
	v := attrs{}
	err := xml.Unmarshal([]byte("<r s=\"127\" u=\"255\" f=\"1.5\"/>"), &v)
	if err != nil || v.S != 127 || v.U != 255 || v.F != 1.5 {
		t.Fatal(v, err)
	}
}

func TestMixedMappingAndInnerXML(t *testing.T) {
	type mixed struct {
		XMLName xml.Name `xml:"r"`
		Text    string   `xml:",chardata"`
		Inner   string   `xml:",innerxml"`
		Ignored string   `xml:"-"`
	}
	const inner = "a<x/>b&amp;c"
	var got mixed
	err := xml.Unmarshal([]byte("<r>"+inner+"</r>"), &got)
	if err != nil || got.Text != "ab&c" || got.Inner != inner ||
		got.Ignored != "" {
		t.Fatal(got, err)
	}
	b, err := xml.Marshal(mixed{Inner: "<x/>", Ignored: "omit"})
	if err != nil || string(b) != "<r><x/></r>" {
		t.Fatal(string(b), err)
	}
	b, err = xml.Marshal(mixed{Text: "<x/>"})
	if err != nil || string(b) != "<r>&lt;x/&gt;</r>" {
		t.Fatal(string(b), err)
	}
}
