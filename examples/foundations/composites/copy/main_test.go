package main

import "testing"

func TestRemoveAt(t *testing.T) {
	for _, i := range []int{0, 1, 3} {
		s := []int{10, 20, 30, 40}
		got := removeAt(s, i)
		if len(got) != 3 || s[3] != 0 {
			t.Fatalf("remove %d: %v / %v", i, got, s)
		}
		for j, v := range got {
			want := (j + 1) * 10
			if j >= i {
				want += 10
			}
			if v != want {
				t.Fatalf("remove %d: index %d = %d", i, j, v)
			}
		}
	}
}
