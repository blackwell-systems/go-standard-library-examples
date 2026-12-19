package main

import "testing"

func TestBatches(t *testing.T) {
	for _, tc := range []struct {
		header              []byte
		limit, width, count int
		ok                  bool
	}{
		{[]byte{0, 0, 0, 9}, 16, 4, 3, true},
		{[]byte{0, 0, 0, 8}, 16, 4, 2, true},
		{[]byte{0, 0, 0, 0}, 0, 4, 0, true},
		{[]byte{0, 0, 0, 17}, 16, 4, 0, false},
		{[]byte{0, 0}, 16, 4, 0, false},
		{[]byte{0, 0, 0, 1}, -1, 4, 0, false},
		{[]byte{0, 0, 0, 1}, 16, 0, 0, false},
		{[]byte{255, 255, 255, 255}, 16, 4, 0, false},
		{[]byte{127, 255, 255, 255}, 2147483647, 2147483647, 1, true},
	} {
		n, ok := batches(tc.header, tc.limit, tc.width)
		if n != tc.count || ok != tc.ok {
			t.Fatalf("batches(%x, %d, %d) = %d, %t", tc.header, tc.limit, tc.width, n, ok)
		}
	}
}
