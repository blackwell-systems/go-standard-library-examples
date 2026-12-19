package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"reflect"
	"testing"
)

func TestValueMapping(t *testing.T) {
	v := Reading{Name: "go", Count: 3, Ready: true,
		Raw: []byte{1, 2}, Ratio: 0.5}
	got, data, err := roundTrip(v)
	if err != nil || !reflect.DeepEqual(v, got) {
		t.Fatal(got, err)
	}
	var dynamic map[string]any
	if err := json.Unmarshal(data, &dynamic); err != nil {
		t.Fatal(err)
	}
	if dynamic["count"] != float64(3) || dynamic["raw"] != "AQI=" {
		t.Fatal(dynamic)
	}
}

func TestUnsupportedAndInvalidTargets(t *testing.T) {
	type node struct {
		Next *node
	}
	n := &node{}
	n.Next = n
	for _, v := range []any{math.Inf(1), math.NaN(), n} {
		_, err := json.Marshal(v)
		var invalid *json.UnsupportedValueError
		if !errors.As(err, &invalid) {
			t.Fatal(err)
		}
	}
	_, err := json.Marshal(make(chan int))
	var unsupported *json.UnsupportedTypeError
	if !errors.As(err, &unsupported) {
		t.Fatal(err)
	}
	var v Reading
	var invalidDestination any = v
	err = json.Unmarshal([]byte("{}"), invalidDestination)
	var target *json.InvalidUnmarshalError
	if !errors.As(err, &target) {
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
