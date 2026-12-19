package main

import (
	"reflect"
	"testing"
)

func TestAdmit(t *testing.T) {
	x := reflect.TypeFor[report]()
	v, err := admit(x, []field{{"Count", "-128"}, {"Name", "oak"}})
	if err != nil || v != (report{"oak", -128}) {
		t.Fatal(v, err)
	}
	for _, f := range [][]field{
		{},
		{{"Name", "oak"}},
		{{"Name", "oak"}, {"Count", "128"}},
		{{"Name", ""}, {"Count", "1"}},
		{{"Name", "oak"}, {"Name", "elm"}},
		{{"Name", "oak"}, {"Unknown", "7"}},
	} {
		if v, err := admit(x, f); err == nil || v != nil {
			t.Fatal(f, v, err)
		}
	}
	if v, err := admit(nil, nil); err == nil || v != nil {
		t.Fatal("nil type")
	}
}

func TestSelectedSchema(t *testing.T) {
	v, err := admit(reflect.TypeFor[summary](), []field{{"Name", "elm"}, {"Count", "128"}})
	if err != nil || v != (summary{128, "elm"}) {
		t.Fatal(v, err)
	}
	if v, err := admit(reflect.TypeFor[struct {
		Name  string
		Count int8
	}](), nil); err == nil || v != nil {
		t.Fatal("unapproved type")
	}
}
