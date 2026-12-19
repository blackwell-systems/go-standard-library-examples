package main

import "testing"

func TestNilMapWritePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("insertion into nil map did not panic")
		}
	}()
	var m map[string]int
	m["read"] = 1
}
