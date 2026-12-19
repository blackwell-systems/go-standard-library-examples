package main

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"os"
	"testing"
)

func TestDispatch(t *testing.T) {
	for _, text := range []string{
		`{"kind":"other","body":{"value":7}}`,
		`{"kind":"reading"}`,
		`{"kind":"reading","body":null}`,
		`{"kind":"reading","body":{"value":"bad"}}`,
	} {
		if got, err := readEnvelope([]byte(text)); err == nil || got != (Reading{}) {
			t.Fatal(text, got, err)
		}
	}
}

func TestRawRetention(t *testing.T) {
	data := []byte(`{"value":7}`)
	var raw json.RawMessage
	if err := raw.UnmarshalJSON(data); err != nil {
		t.Fatal(err)
	}
	data[2] = 'X'
	if string(raw) != `{"value":7}` {
		t.Fatal(string(raw))
	}
	clone := jsontext.Value(raw).Clone()
	raw[2] = 'Y'
	if string(clone) != `{"value":7}` {
		t.Fatal(string(clone))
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
