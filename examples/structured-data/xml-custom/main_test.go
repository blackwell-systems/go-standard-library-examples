package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"testing"
)

func TestValidation(t *testing.T) {
	v := level(2)
	if err := xml.Unmarshal([]byte("<level>8</level>"), &v); err == nil || v != 2 {
		t.Fatal(v, err)
	}
	if err := xml.Unmarshal([]byte("<level>4</level>"), &v); err != nil || v != 4 {
		t.Fatal(v, err)
	}
	if _, err := xml.Marshal(level(8)); err == nil {
		t.Fatal("encoded invalid level")
	}
}

type emptyConsumer struct{}

func (*emptyConsumer) UnmarshalXML(*xml.Decoder, xml.StartElement) error {
	return nil
}

type rawConsumer struct{}

func (*rawConsumer) UnmarshalXML(d *xml.Decoder, _ xml.StartElement) error {
	_, err := d.RawToken()
	return err
}

func TestConsumption(t *testing.T) {
	for _, v := range []any{&emptyConsumer{}, &rawConsumer{}} {
		if err := xml.Unmarshal([]byte("<r>value</r>"), v); err == nil {
			t.Fatal("accepted invalid custom consumption", v)
		}
	}
}

type marker string

func (marker) MarshalText() ([]byte, error) {
	return nil, errors.New("unexpected text encoding")
}

func (*marker) UnmarshalText([]byte) error {
	return errors.New("unexpected text decoding")
}

func (m marker) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(string(m), start)
}

func (m *marker) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		return err
	}
	*m = marker(s)
	return nil
}

func (m marker) MarshalXMLAttr(name xml.Name) (xml.Attr, error) {
	if m == "" {
		return xml.Attr{}, nil
	}
	return xml.Attr{Name: name, Value: string(m)}, nil
}

func (m *marker) UnmarshalXMLAttr(a xml.Attr) error {
	*m = marker(a.Value)
	return nil
}

type marked struct {
	XMLName xml.Name `xml:"r"`
	A       marker   `xml:"a,attr"`
	B       marker   `xml:"b"`
}

func TestDispatch(t *testing.T) {
	v := marked{A: "attr", B: "element"}
	b, err := xml.Marshal(v)
	if err != nil || string(b) != "<r a=\"attr\"><b>element</b></r>" {
		t.Fatal(string(b), err)
	}
	var got marked
	if err := xml.Unmarshal(b, &got); err != nil || got.A != v.A || got.B != v.B {
		t.Fatal(got, err)
	}
	b, err = xml.Marshal(marked{B: "element"})
	if err != nil || string(b) != "<r><b>element</b></r>" {
		t.Fatal(string(b), err)
	}
}

type textOnly string

func (m *textOnly) UnmarshalText(b []byte) error {
	*m = textOnly(b)
	return nil
}

func TestDirectCharacterData(t *testing.T) {
	var v textOnly
	err := xml.Unmarshal([]byte("<r>a<x>b</x>c</r>"), &v)
	if err != nil || v != "ac" {
		t.Fatal(v, err)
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

type copiedLevel int

func (v copiedLevel) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	return d.DecodeElement((*int)(&v), &start)
}

func TestValueReceiver(t *testing.T) {
	v := copiedLevel(2)
	if err := xml.Unmarshal([]byte("<level>4</level>"), &v); err != nil {
		t.Fatal(err)
	}
	if v != 2 {
		t.Fatal(v)
	}
}
