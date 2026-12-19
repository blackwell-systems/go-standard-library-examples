package main

import (
	"testing"
)

func TestPrefix(t *testing.T) {
	q, tail, err := prefix(`"go" tail`)
	if err != nil || q != `"go"` || tail != " tail" {
		t.Fatal(q, tail, err)
	}
	if _, _, err := prefix(` "go"`); err == nil {
		t.Fatal("accepted leading space")
	}
}
