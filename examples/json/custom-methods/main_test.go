package main

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"os"
	"testing"
)

var (
	_ jsonv2.MarshalerTo     = Count(0)
	_ jsonv2.UnmarshalerFrom = (*Count)(nil)
)

type invalid struct{}

func (invalid) MarshalJSON() ([]byte, error) { return []byte("["), nil }

type none struct{}

func (none) MarshalJSONTo(*jsontext.Encoder) error { return nil }

type fallback int

func (fallback) MarshalJSONTo(*jsontext.Encoder) error { return errors.ErrUnsupported }

func TestMethodDispatch(t *testing.T) {
	for _, marshal := range []func(any) ([]byte, error){
		json.Marshal, func(v any) ([]byte, error) { return jsonv2.Marshal(v) },
	} {
		got, err := marshal(Label("go"))
		if err != nil || string(got) != `"json:go"` {
			t.Fatal(string(got), err)
		}
		if _, err := marshal(invalid{}); err == nil {
			t.Fatal("accepted invalid custom value")
		}
	}
	got, err := jsonv2.Marshal(fallback(8))
	if err != nil || string(got) != "8" {
		t.Fatal(string(got), err)
	}
	if _, err := jsonv2.Marshal(none{}); err == nil {
		t.Fatal("accepted zero-value method output")
	}
	v := Count(9)
	if err := jsonv2.Unmarshal([]byte(`"bad"`), &v); err == nil || v != 9 {
		t.Fatal(v, err)
	}
}

type wrapped struct {
	N int
}

func (v wrapped) MarshalJSON() ([]byte, error) {
	type plain wrapped
	return json.Marshal(plain(v))
}

func TestDefinedType(t *testing.T) {
	got, err := json.Marshal(wrapped{N: 3})
	if err != nil || string(got) != `{"N":3}` {
		t.Fatal(string(got), err)
	}
}

type twice struct{}

func (twice) MarshalJSONTo(e *jsontext.Encoder) error {
	if err := e.WriteToken(jsontext.Int(1)); err != nil {
		return err
	}
	return e.WriteToken(jsontext.Int(2))
}

func TestCallerPrecedesMethod(t *testing.T) {
	m := jsonv2.MarshalToFunc(func(e *jsontext.Encoder, v Count) error {
		return e.WriteToken(jsontext.String("caller"))
	})
	got, err := jsonv2.Marshal(Count(7), jsonv2.WithMarshalers(m))
	if err != nil || string(got) != `"caller"` {
		t.Fatal(string(got), err)
	}
	if _, err := jsonv2.Marshal(twice{}); err == nil {
		t.Fatal("accepted two values from one method")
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
