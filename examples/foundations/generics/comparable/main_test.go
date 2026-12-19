package main

import "testing"

func TestInterfaceComparisonPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected comparison panic")
		}
	}()
	Equal[any]([]int{1}, []int{1})
}
