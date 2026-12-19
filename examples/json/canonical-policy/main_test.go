package main

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"os"
	"strings"
	"testing"
)

func TestCanonicalEquality(t *testing.T) {
	a, err := canonical([]byte(`{"b":1.0,"a":1e2}`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := canonical([]byte(`{ "a":100,"b":1 }`))
	if err != nil || string(a) != string(b) || string(a) != `{"a":100,"b":1}` {
		t.Fatal(string(a), string(b), err)
	}
	if _, err := canonical([]byte(`{"x":1,"x":2}`)); err == nil {
		t.Fatal("accepted duplicate names")
	}
}

func TestPinnedDepth(t *testing.T) {
	for _, depth := range []int{10000, 10001} {
		v := jsontext.Value(strings.Repeat("[", depth) + "0" + strings.Repeat("]", depth))
		if v.IsValid() != (depth == 10000) {
			t.Fatal(depth)
		}
	}
}

func TestCanonicalPrecision(t *testing.T) {
	data := []byte("9007199254740993")
	a, err := canonical(data)
	if err != nil || string(a) != "9007199254740992" {
		t.Fatal(string(a), err)
	}
	b, err := preserveInteger(data)
	if err != nil || !bytes.Equal(b, data) {
		t.Fatal(string(b), err)
	}
}

func TestDeterministicIsNotCanonical(t *testing.T) {
	v := map[string]int64{"z": 1, "a": 9007199254740993}
	for range 8 {
		got, err := jsonv2.Marshal(v, jsonv2.Deterministic(true))
		if err != nil || string(got) != `{"a":9007199254740993,"z":1}` {
			t.Fatal(string(got), err)
		}
		c, err := canonical(got)
		if err != nil || string(c) != `{"a":9007199254740992,"z":1}` {
			t.Fatal(string(c), err)
		}
	}
}

func TestSyntaxPolicyOptions(t *testing.T) {
	duplicate := jsontext.Value(`{"x":1,"x":2}`)
	invalid := jsontext.Value{'"', 0xff, '"'}
	if duplicate.IsValid() || invalid.IsValid() {
		t.Fatal("default policy accepted invalid input")
	}
	if !duplicate.IsValid(jsontext.AllowDuplicateNames(true)) ||
		!invalid.IsValid(jsontext.AllowInvalidUTF8(true)) {
		t.Fatal("explicit policy did not permit input")
	}
	var got map[string]int
	if err := jsonv2.Unmarshal(duplicate, &got, jsontext.AllowDuplicateNames(true)); err != nil ||
		got["x"] != 2 || len(got) != 1 {
		t.Fatal(got, err)
	}
	var s string
	if err := jsonv2.Unmarshal(invalid, &s, jsontext.AllowInvalidUTF8(true)); err != nil ||
		s != "\uFFFD" {
		t.Fatal(s, err)
	}
}

func TestSemanticDepthBoundary(t *testing.T) {
	for _, depth := range []int{10000, 10001} {
		data := []byte(strings.Repeat("[", depth) + "0" + strings.Repeat("]", depth))
		for _, decode := range []func([]byte, any) error{
			json.Unmarshal,
			func(b []byte, v any) error { return jsonv2.Unmarshal(b, v) },
		} {
			var v any
			if err := decode(data, &v); (err == nil) != (depth == 10000) {
				t.Fatal(depth, err)
			}
		}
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
