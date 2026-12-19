package main

import (
	"bytes"
	"encoding"
	"os"
	"strings"
	"testing"
	"uuid"
)

var (
	_ encoding.TextMarshaler   = uuid.UUID{}
	_ encoding.TextAppender    = uuid.UUID{}
	_ encoding.TextUnmarshaler = (*uuid.UUID)(nil)
)

func TestTextRepresentations(t *testing.T) {
	const canonical = "919108f7-52d1-4320-9bac-f847db4148a8"
	want := uuid.MustParse(canonical)
	for _, s := range []string{
		canonical,
		"{" + canonical + "}",
		"urn:uuid:" + canonical,
		strings.ReplaceAll(canonical, "-", ""),
		strings.ToUpper(canonical),
	} {
		got, err := uuid.Parse(s)
		if err != nil || got != want || got.String() != canonical {
			t.Fatal(s, got, err)
		}
	}
	b, err := want.MarshalText()
	if err != nil || string(b) != canonical {
		t.Fatal(string(b), err)
	}
	dst := make([]byte, 3, 64)
	copy(dst, "id=")
	b, err = want.AppendText(dst)
	if err != nil || string(b) != "id="+canonical {
		t.Fatal(string(b), err)
	}
}

func TestMalformedAndReceiverPreservation(t *testing.T) {
	const canonical = "919108f7-52d1-4320-9bac-f847db4148a8"
	want := uuid.MustParse(canonical)
	for _, s := range []string{
		"URN:UUID:" + canonical, "{" + canonical,
		" " + canonical, canonical + " ", canonical[:35],
		"g" + canonical[1:], canonical[:8] + "_" + canonical[9:],
		"919108f75-2d1-4320-9bac-f847db4148a8",
	} {
		if _, err := uuid.Parse(s); err == nil {
			t.Fatal("accepted", s)
		}
		dst := want
		if err := dst.UnmarshalText([]byte(s)); err == nil || dst != want {
			t.Fatal("pinned receiver preservation", s, dst, err)
		}
	}
	dst := uuid.Nil()
	if err := dst.UnmarshalText([]byte(canonical)); err != nil || dst != want {
		t.Fatal(dst, err)
	}
}

func TestSentinelsAndPolicy(t *testing.T) {
	var zero uuid.UUID
	if zero != uuid.Nil() || uuid.Max().String() !=
		"ffffffff-ffff-ffff-ffff-ffffffffffff" {
		t.Fatal("sentinels")
	}
	for _, s := range []string{
		uuid.Nil().String(), uuid.Max().String(),
		"f81d4fae-7dec-11d0-a765-00a0c91e6bf6",
		"919108f7-52d1-4320-1bac-f847db4148a8",
	} {
		if _, err := uuid.Parse(s); err != nil {
			t.Fatal("representation rejected", s, err)
		}
		if _, err := eventID(s); err == nil {
			t.Fatal("application policy accepted", s)
		}
	}
	if _, err := eventID("017f22e2-79b0-7cc3-98c4-dc0c0c07398f"); err != nil {
		t.Fatal(err)
	}
}

func TestMustParsePanic(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	_ = uuid.MustParse("invalid")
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
