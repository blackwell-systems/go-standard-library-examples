package main

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"os"
	"testing"
	"time"
)

func TestMigrationPolicies(t *testing.T) {
	old, current, err := nilDefaults()
	if err != nil || string(old) != `{"items":null,"index":null}` ||
		string(current) != `{"items":[],"index":{}}` {
		t.Fatal(string(old), string(current), err)
	}
	var v any
	for _, input := range []string{`{"x":1,"x":2}`, `"\ud800"`} {
		if err := json.Unmarshal([]byte(input), &v); err != nil {
			t.Fatal(input, err)
		}
		if err := jsonv2.Unmarshal([]byte(input), &v); err == nil {
			t.Fatal("unexpected acceptance", input)
		}
	}
	array := [2]byte{1, 2}
	a, err := json.Marshal(array)
	if err != nil {
		t.Fatal(err)
	}
	b, err := jsonv2.Marshal(array)
	if err != nil || string(a) != "[1,2]" || string(b) != `"AQI="` {
		t.Fatal(string(a), string(b), err)
	}
}

func TestDuration(t *testing.T) {
	const want = 90 * time.Second
	_, err := jsonv2.Marshal(want)
	var semantic *jsonv2.SemanticError
	if !errors.As(err, &semantic) {
		t.Fatal(err)
	}
	data, err := durationNano(want)
	if err != nil || string(data) != "90000000000" {
		t.Fatal(string(data), err)
	}
	var got time.Duration
	if err := jsonv2.Unmarshal(data, &got, json.FormatDurationAsNano(true)); err != nil || got != want {
		t.Fatal(got, err)
	}
	m := jsonv2.MarshalToFunc(func(e *jsontext.Encoder, v time.Duration) error {
		return e.WriteToken(jsontext.String(v.String()))
	})
	u := jsonv2.UnmarshalFromFunc(func(d *jsontext.Decoder, v *time.Duration) error {
		tok, err := d.ReadToken()
		if err != nil {
			return err
		}
		if tok.Kind() != jsontext.KindString {
			return errors.New("expected duration string")
		}
		next, err := time.ParseDuration(tok.String())
		if err == nil {
			*v = next
		}
		return err
	})
	data, err = jsonv2.Marshal(want, jsonv2.WithMarshalers(m))
	if err != nil || string(data) != `"1m30s"` {
		t.Fatal(string(data), err)
	}
	got = 0
	if err := jsonv2.Unmarshal(data, &got, jsonv2.WithUnmarshalers(u)); err != nil || got != want {
		t.Fatal(got, err)
	}
}

func TestPartialMutation(t *testing.T) {
	type record struct {
		A int
		B int
		C int
	}
	old, current := record{9, 9, 9}, record{9, 9, 9}
	data := []byte(`{"A":1,"B":"bad","C":3}`)
	if err := json.Unmarshal(data, &old); err == nil {
		t.Fatal("v1 accepted wrong type")
	}
	if err := jsonv2.Unmarshal(data, &current); err == nil {
		t.Fatal("v2 accepted wrong type")
	}
	if old != (record{1, 9, 3}) || current != (record{1, 9, 9}) {
		t.Fatal(old, current)
	}
}

func TestLegacySliceMerge(t *testing.T) {
	type item struct {
		X int
		Y int
	}
	old := []item{{X: 1}}
	current := []item{{X: 1}}
	compatible := []item{{X: 1}}
	data := []byte(`[{"Y":2}]`)
	if err := json.Unmarshal(data, &old); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal(data, &current); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal(data, &compatible, json.MergeWithLegacySemantics(true)); err != nil {
		t.Fatal(err)
	}
	if len(old) != 1 || len(current) != 1 || len(compatible) != 1 {
		t.Fatal(old, current, compatible)
	}
	if old[0] != (item{1, 2}) || current[0] != (item{0, 2}) || compatible[0] != old[0] {
		t.Fatal(old, current, compatible)
	}
}

func TestRemovedTagOptions(t *testing.T) {
	type embedded struct {
		N int
	}
	v := struct {
		E embedded       `json:",inline"`
		X map[string]int `json:",unknown"`
	}{embedded{7}, map[string]int{"x": 1}}
	data, err := jsonv2.Marshal(v)
	if err != nil || string(data) != `{"E":{"N":7},"X":{"x":1}}` {
		t.Fatal(string(data), err)
	}
	invalid := struct {
		V []byte `json:",format:array"`
	}{V: []byte{1}}
	if _, err := jsonv2.Marshal(invalid); err == nil {
		t.Fatal("accepted removed format option")
	}
}

func TestErrorLayers(t *testing.T) {
	var v struct {
		N int
	}
	err := jsonv2.Unmarshal([]byte(`{"N":"bad"}`), &v)
	var semantic *jsonv2.SemanticError
	if !errors.As(err, &semantic) {
		t.Fatal(err)
	}
	err = jsonv2.Unmarshal([]byte(`{"N":1,"N":2}`), &v)
	var syntax *jsontext.SyntacticError
	if !errors.As(err, &syntax) || !errors.Is(err, jsontext.ErrDuplicateName) {
		t.Fatal(err)
	}
}

func TestNullIntoExistingValues(t *testing.T) {
	type record struct{ A int }
	old, current, compatible := 7, 7, 7
	data := []byte("null")
	if err := json.Unmarshal(data, &old); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal(data, &current); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal(data, &compatible, json.MergeWithLegacySemantics(true)); err != nil {
		t.Fatal(err)
	}
	if old != 7 || current != 0 || compatible != old {
		t.Fatal(old, current, compatible)
	}
	a, b, c := record{5}, record{5}, record{5}
	if err := json.Unmarshal(data, &a); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal(data, &b); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal(data, &c, json.MergeWithLegacySemantics(true)); err != nil {
		t.Fatal(err)
	}
	if a != (record{5}) || b != (record{}) || c != a {
		t.Fatal(a, b, c)
	}
}

func TestPresetInterface(t *testing.T) {
	type record struct{ X, Y int }
	data := []byte(`{"Y":2}`)
	var old, current any = record{1, 1}, record{1, 1}
	if err := json.Unmarshal(data, &old); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal(data, &current); err != nil {
		t.Fatal(err)
	}
	m, ok := old.(map[string]any)
	if !ok || len(m) != 1 || m["Y"] != float64(2) {
		t.Fatal(old)
	}
	if got, ok := current.(record); !ok || got != (record{1, 2}) {
		t.Fatal(current)
	}
	a, b := &record{1, 1}, &record{1, 1}
	old, current = a, b
	if err := json.Unmarshal(data, &old); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal(data, &current); err != nil {
		t.Fatal(err)
	}
	if old != a || current != b || *a != (record{1, 2}) || *b != *a {
		t.Fatal(old, current)
	}
	old, current = float64(5), float64(5)
	if err := json.Unmarshal([]byte("6"), &old); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal([]byte("6"), &current); err != nil {
		t.Fatal(err)
	}
	if old != float64(6) || current != float64(6) {
		t.Fatal(old, current)
	}
}

func TestDurationNoDefaultDecode(t *testing.T) {
	got := 7 * time.Second
	err := jsonv2.Unmarshal([]byte("90000000000"), &got)
	var semantic *jsonv2.SemanticError
	if !errors.As(err, &semantic) || got != 7*time.Second {
		t.Fatal(got, err)
	}
	var old time.Duration
	if err := json.Unmarshal([]byte("90000000000"), &old); err != nil || old != 90*time.Second {
		t.Fatal(old, err)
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
