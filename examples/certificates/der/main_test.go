package main

import (
	"bytes"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"testing"
	"time"
)

func mustDER(t *testing.T, v any) []byte {
	t.Helper()
	p, e := asn1.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	return p
}
func envelope(p []byte) []byte { return pem.EncodeToMemory(&pem.Block{Type: "RECORD", Bytes: p}) }
func TestRecordAdmission(t *testing.T) {
	raw := mustDER(t, record{7, "cedar"})
	good := envelope(raw)
	if got, e := decodeRecord(good); e != nil || got != (record{7, "cedar"}) {
		t.Fatal(got, e)
	}
	extraField := mustDER(t, struct {
		ID    int
		Name  string `asn1:"utf8"`
		Extra int
	}{7, "cedar", 1})
	wrong := pem.EncodeToMemory(&pem.Block{Type: "OTHER", Bytes: raw})
	malformed := []byte("-----BEGIN RECORD-----\n!\n-----END RECORD-----\n")
	skipped := append(bytes.Clone(malformed), good...)
	if b, rest := pem.Decode(skipped); b == nil || len(rest) != 0 {
		t.Fatal("control: Decode must find later block")
	}
	for _, bad := range [][]byte{nil, wrong, skipped, append(bytes.Clone(good), '\n'), append([]byte("junk\n"), good...), append(bytes.Clone(good), good...), envelope(append(bytes.Clone(raw), 2, 1, 1)), envelope(extraField), envelope(mustDER(t, record{0, "cedar"})), bytes.Repeat([]byte{'x'}, 4097)} {
		if got, e := decodeRecord(bad); e == nil || got != (record{}) {
			t.Fatal("admitted malformed record", got, e)
		}
	}
}
func TestDERBoundaryAndErrors(t *testing.T) {
	raw := mustDER(t, 7)
	tail := mustDER(t, 8)
	var n int
	rest, e := asn1.Unmarshal(append(bytes.Clone(raw), tail...), &n)
	if e != nil || n != 7 || !bytes.Equal(rest, tail) {
		t.Fatal(n, rest, e)
	}
	var syntax asn1.SyntaxError
	var structure asn1.StructuralError
	if _, e = asn1.Unmarshal([]byte{2, 2, 1}, &n); !errors.As(e, &syntax) {
		t.Fatal(e)
	}
	if _, e = asn1.Unmarshal(mustDER(t, "a"), &n); !errors.As(e, &structure) {
		t.Fatal(e)
	}
}
func TestSequenceAndPEMRest(t *testing.T) {
	raw := mustDER(t, struct {
		ID    int
		Extra int
	}{7, 9})
	var short struct{ ID int }
	rest, e := asn1.Unmarshal(raw, &short)
	if e != nil || short.ID != 7 || len(rest) != 0 {
		t.Fatal(short, rest, e)
	}
	p := envelope(raw)
	b, rest := pem.Decode(append(bytes.Clone(p), p...))
	if b == nil || !bytes.Equal(rest, p) || !bytes.Equal(b.Bytes, raw) {
		t.Fatal("PEM rest")
	}
	b, rest = pem.Decode([]byte("not PEM"))
	if b != nil || string(rest) != "not PEM" {
		t.Fatal("invalid PEM")
	}
}
func TestOIDBitsTime(t *testing.T) {
	oid := asn1.ObjectIdentifier{2, 5, 29, 17}
	p := mustDER(t, oid)
	var got asn1.ObjectIdentifier
	rest, e := asn1.Unmarshal(p, &got)
	if e != nil || len(rest) != 0 || !got.Equal(oid) {
		t.Fatal(got, e)
	}
	bits := asn1.BitString{Bytes: []byte{0xa0}, BitLength: 3}
	var b asn1.BitString
	rest, e = asn1.Unmarshal(mustDER(t, bits), &b)
	if e != nil || len(rest) != 0 || b.At(0) != 1 || b.At(1) != 0 || b.At(2) != 1 || b.At(3) != 0 {
		t.Fatal(b, e)
	}
	now := time.Date(2035, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, param := range []string{"utc", "generalized"} {
		p, e := asn1.MarshalWithParams(now, param)
		if e != nil {
			t.Fatal(e)
		}
		var out time.Time
		rest, e := asn1.UnmarshalWithParams(p, &out, param)
		if e != nil || len(rest) != 0 || !out.Equal(now) {
			t.Fatal(param, out, e)
		}
	}
}
