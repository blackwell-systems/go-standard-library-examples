package main

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestPresence(t *testing.T) {
	for _, tc := range []struct {
		data string
		want Optional[bool]
	}{
		{"{}", Optional[bool]{}},
		{`{"enabled":null}`, Optional[bool]{Present: true, Null: true}},
		{`{"enabled":false}`, Optional[bool]{Present: true}},
		{`{"enabled":true}`, Optional[bool]{Present: true, Value: true}},
	} {
		got, err := readPatch([]byte(tc.data))
		if err != nil || got != tc.want {
			t.Fatal(tc, got, err)
		}
	}
}

func TestReceiverPolicy(t *testing.T) {
	v := Optional[bool]{Present: true, Value: true}
	if err := json.Unmarshal([]byte("42"), &v); err == nil ||
		v != (Optional[bool]{Present: true, Value: true}) {
		t.Fatal(v, err)
	}
	var patch struct {
		Enabled Optional[bool] `json:"enabled"`
	}
	if err := json.Unmarshal([]byte(`{"enabled":true}`), &patch); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte("{}"), &patch); err != nil {
		t.Fatal(err)
	}
	if !patch.Enabled.Present || !patch.Enabled.Value {
		t.Fatal("absent field unexpectedly reset reused destination")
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
