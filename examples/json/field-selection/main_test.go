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

func TestFieldSelection(t *testing.T) {
	v := Fields{Name: "go", Number: 7, Ignored: "secret", private: "hidden"}
	old, current, err := compare(v)
	if err != nil || string(old) != `{"label":"go","n":"7"}` ||
		string(current) != `{"label":"go","zero":0,"n":"7"}` {
		t.Fatal(string(old), string(current), err)
	}
}

func TestCaseAndUnknown(t *testing.T) {
	type target struct {
		Name string
	}
	var old, current target
	if err := json.Unmarshal([]byte(`{"name":"go"}`), &old); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal([]byte(`{"name":"go"}`), &current); err != nil {
		t.Fatal(err)
	}
	if old.Name != "go" || current.Name != "" {
		t.Fatal(old, current)
	}
	if err := jsonv2.Unmarshal([]byte(`{"name":"go"}`), &current,
		jsonv2.MatchCaseInsensitiveNames(true)); err != nil || current.Name != "go" {
		t.Fatal(current, err)
	}
	if err := jsonv2.Unmarshal([]byte(`{"extra":1}`), &current,
		jsonv2.RejectUnknownMembers(true)); err == nil {
		t.Fatal("accepted unknown field")
	}
}

func TestRejectUnknownMembersWithEmbeddedFallback(t *testing.T) {
	const input = `{"a":1,"b":2}`
	opts := jsonv2.RejectUnknownMembers(true)
	var closed struct {
		A int `json:"a"`
	}
	if err := jsonv2.Unmarshal([]byte(input), &closed, opts); !errors.Is(err, jsonv2.ErrUnknownName) {
		t.Fatal("expected unknown-name error", err)
	}

	var extensible struct {
		A     int            `json:"a"`
		Extra jsontext.Value `json:",embed"`
	}
	if err := jsonv2.Unmarshal([]byte(input), &extensible, opts); err != nil {
		t.Fatal(err)
	}
	if extensible.A != 1 || string(extensible.Extra) != `{"b":2}` {
		t.Fatal(extensible.A, string(extensible.Extra))
	}
}

type marker int

func (m marker) IsZero() bool { return m == 9 }

func TestOmitZeroMethod(t *testing.T) {
	v := struct {
		M marker `json:"m,omitzero"`
	}{M: 9}
	for _, encode := range []func(any) ([]byte, error){
		json.Marshal, func(v any) ([]byte, error) { return jsonv2.Marshal(v) },
	} {
		got, err := encode(v)
		if err != nil || string(got) != "{}" {
			t.Fatal(string(got), err)
		}
	}
}

func TestEmbeddedSelection(t *testing.T) {
	type Embedded struct {
		N int
	}
	v := struct {
		E Embedded `json:",embed"`
	}{E: Embedded{N: 7}}
	got, err := jsonv2.Marshal(v)
	if err != nil || string(got) != `{"N":7}` {
		t.Fatal(string(got), err)
	}
}

func TestAmbiguousCase(t *testing.T) {
	type target struct {
		A int `json:"foo_bar"`
		B int `json:"fooBar"`
	}
	var v target
	err := jsonv2.Unmarshal([]byte(`{"FOOBAR":7}`), &v,
		jsonv2.MatchCaseInsensitiveNames(true))
	if err == nil {
		t.Fatal("accepted ambiguous match", v)
	}
	if err := jsonv2.Unmarshal([]byte(`{"fooBar":7}`), &v,
		jsonv2.MatchCaseInsensitiveNames(true)); err != nil || v.B != 7 {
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
