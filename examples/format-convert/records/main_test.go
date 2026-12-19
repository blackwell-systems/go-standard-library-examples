package main

import (
	"errors"
	"strconv"
	"testing"
)

func TestBool(t *testing.T) {
	for _, s := range []string{"1", "t", "T", "TRUE", "true", "True"} {
		if b, err := strconv.ParseBool(s); err != nil || !b {
			t.Fatal(s, b, err)
		}
	}
	for _, s := range []string{"0", "f", "F", "FALSE", "false", "False"} {
		if b, err := strconv.ParseBool(s); err != nil || b {
			t.Fatal(s, b, err)
		}
	}
	for _, s := range []string{"yes", " true", "TrUe"} {
		if _, err := strconv.ParseBool(s); !errors.Is(err, strconv.ErrSyntax) {
			t.Fatal(s, err)
		}
	}
	if strconv.FormatBool(false) != "false" || string(appendFields([]byte("x "), 443, true)) != "x port=443 secure=true" {
		t.Fatal("boolean representation")
	}
}
