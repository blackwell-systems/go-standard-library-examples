package main

import "testing"

func TestClone(t *testing.T) {
	n := 1
	a := Record{
		ID: 7, Header: [4]byte{1}, Data: []byte("AB"),
		Labels: map[string]string{"state": "new"}, Count: &n,
	}
	b := clone(a)
	b.ID = 8
	b.Header[0] = 9
	b.Data[0] = 'X'
	b.Labels["state"] = "done"
	*b.Count = 2
	if a.ID != 7 || a.Header[0] != 1 || string(a.Data) != "AB" ||
		a.Labels["state"] != "new" || *a.Count != 1 {
		t.Fatal("clone changed source")
	}
	z := clone(Record{})
	if z.Data != nil || z.Labels != nil || z.Count != nil {
		t.Fatal("clone changed nil fields")
	}
	e := clone(Record{Data: []byte{}, Labels: map[string]string{}})
	if e.Data == nil || e.Labels == nil {
		t.Fatal("clone changed empty fields")
	}
}
