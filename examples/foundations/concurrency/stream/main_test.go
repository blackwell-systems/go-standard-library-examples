package main

import (
	"slices"
	"testing"
)

func TestDrain(t *testing.T) {
	for range 100 {
		results, done := stream(nil, []int{2, 3, 4, 5})
		var got []int
		for n := range results {
			got = append(got, n)
		}
		<-done
		slices.Sort(got)
		if !slices.Equal(got, []int{4, 9, 16, 25}) {
			t.Fatal(got)
		}
	}
}

func TestEarlyExit(t *testing.T) {
	values := make([]int, 100)
	for range 100 {
		if !takeOne(values) || takeOne(nil) {
			t.Fatal("unexpected receive status")
		}
	}
}

func TestNoConsumer(t *testing.T) {
	for range 100 {
		stop := make(chan struct{})
		results, done := stream(stop, make([]int, 100))
		close(stop)
		<-done
		if _, ok := <-results; ok {
			t.Fatal("result stream not closed")
		}
	}
}
