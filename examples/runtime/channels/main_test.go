package main

import (
	"reflect"
	"testing"
)

func TestChannel(t *testing.T) {
	c := reflect.MakeChan(reflect.TypeFor[chan int](), 1)
	if !c.TrySend(reflect.ValueOf(7)) || c.TrySend(reflect.ValueOf(8)) {
		t.Fatal("send")
	}
	v, ok := c.TryRecv()
	if !ok || v.Int() != 7 {
		t.Fatal(v, ok)
	}
	v, ok = c.TryRecv()
	if ok || v.IsValid() {
		t.Fatal("empty")
	}
	c.Close()
	v, ok = c.TryRecv()
	if ok || !v.IsValid() || v.Int() != 0 {
		t.Fatal("closed")
	}
}

func TestSelect(t *testing.T) {
	c := make(chan int, 1)
	v := reflect.ValueOf(c)
	cases := []reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: v}, {Dir: reflect.SelectDefault}}
	i, _, ok := reflect.Select(cases)
	if i != 1 || ok {
		t.Fatal(i, ok)
	}
	c <- 4
	i, x, ok := reflect.Select(cases)
	if i != 0 || !ok || x.Int() != 4 {
		t.Fatal(i, x, ok)
	}
}

func TestSum(t *testing.T) {
	if got := sum(nil); got != 0 {
		t.Fatal(got)
	}
	closed := make(chan int)
	close(closed)
	if got := sum([]<-chan int{closed, closed}); got != 0 {
		t.Fatal(got)
	}
}
