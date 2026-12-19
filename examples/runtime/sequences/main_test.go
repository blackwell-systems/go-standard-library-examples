package main

import (
	"reflect"
	"testing"
)

func TestFirstTwo(t *testing.T) {
	n := 0
	seq := func(yield func(int, int) bool) {
		for i := range 5 {
			n++
			if !yield(i, i+10) {
				return
			}
		}
	}
	for _, x := range []any{[]int{10, 11, 12}, seq} {
		got, err := firstTwo(x)
		if err != nil || !reflect.DeepEqual(got, []int64{10, 11}) {
			t.Fatal(got, err)
		}
	}
	if n != 2 {
		t.Fatal(n)
	}
	if got, err := firstTwo([]int{}); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	for _, x := range []any{nil, (func(func(int, int) bool))(nil), (*[2]int)(nil), func() {}, 3, []string{"a"}} {
		if got, err := firstTwo(x); err == nil {
			t.Fatalf("accepted %T: %v", x, got)
		}
	}
}
