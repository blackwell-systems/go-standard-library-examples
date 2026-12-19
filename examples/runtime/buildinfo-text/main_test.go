package main

import (
	"reflect"
	"runtime/debug"
	"testing"
)

func TestRoundtrip(t *testing.T) {
	text := example().String()
	x, err := debug.ParseBuildInfo(text)
	if err != nil {
		t.Fatal(err)
	}
	want := example()
	want.GoVersion = ""
	want.Deps[0].Sum = ""
	if !reflect.DeepEqual(x, want) {
		t.Fatalf("got %#v, want %#v", x, want)
	}
}
