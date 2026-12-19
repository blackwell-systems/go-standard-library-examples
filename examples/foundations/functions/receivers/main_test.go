package main

import "testing"

func TestReceivers(t *testing.T) {
	r := Record{Count: 1, Data: []byte("AB")}
	r.Mark()
	if r.Count != 1 || string(r.Data) != "XB" {
		t.Fatal("value receiver must copy fields but share bytes")
	}
	r.Add(2)
	if r.Count != 3 {
		t.Fatal("pointer receiver must update original count")
	}
}
