package main

import "testing"

func TestSliceToArray(t *testing.T) {
	s := []byte{1, 2, 3, 4}
	a := [4]byte(s)
	p := (*[4]byte)(s)
	s[0] = 99
	if a[0] != 1 || p[0] != 99 {
		t.Fatal(a, p)
	}
	for _, convert := range []func([]byte){
		func(s []byte) { _ = [4]byte(s) },
		func(s []byte) { _ = (*[4]byte)(s) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("short slice conversion did not panic")
				}
			}()
			convert(s[:3])
		}()
	}
}
