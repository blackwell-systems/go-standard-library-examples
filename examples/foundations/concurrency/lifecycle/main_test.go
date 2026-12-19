package main

import (
	"slices"
	"testing"
)

func TestFirst(t *testing.T) {
	for range 100 {
		if v, ok := first([]int{2, 3, 4}); v != 4 || !ok {
			t.Fatal(v, ok)
		}
	}
	if v, ok := first(nil); v != 0 || ok {
		t.Fatal(v, ok)
	}
}

func TestDrain(t *testing.T) {
	out, done := squares(nil, []int{2, 3, 4})
	var got []int
	for v := range out {
		got = append(got, v)
	}
	<-done
	if !slices.Equal(got, []int{4, 9, 16}) {
		t.Fatal(got)
	}
}

func TestStopWithoutConsumer(t *testing.T) {
	stop := make(chan struct{})
	out, done := squares(stop, []int{2, 3, 4})
	close(stop)
	<-done
	if _, ok := <-out; ok {
		t.Fatal("output not closed")
	}
}
