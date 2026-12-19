package main

import (
	"reflect"
	"testing"
)

func TestMap(t *testing.T) {
	m := map[string]int{"zero": 0}
	v := reflect.ValueOf(m)
	if !v.MapIndex(reflect.ValueOf("zero")).IsValid() || v.MapIndex(reflect.ValueOf("missing")).IsValid() {
		t.Fatal("presence")
	}
	v.SetMapIndex(reflect.ValueOf("zero"), reflect.Value{})
	if len(m) != 0 {
		t.Fatal(m)
	}
	it := v.MapRange()
	it.Reset(reflect.ValueOf(map[string]int{"a": 1}))
	if !it.Next() || it.Key().String() != "a" {
		t.Fatal("reset")
	}
	it.Reset(reflect.Value{})
	it.Reset(v)
	if it.Next() {
		t.Fatal("empty map")
	}
}
func TestSeq(t *testing.T) {
	if got := prefix(reflect.ValueOf([]int{1, 2, 3})); !reflect.DeepEqual(got, []int64{1, 2}) {
		t.Fatal(got)
	}
	n := 0
	seq := func(yield func(int, int) bool) {
		for i := range 5 {
			n++
			if !yield(i, i+10) {
				return
			}
		}
	}
	if got := prefix(reflect.ValueOf(seq)); !reflect.DeepEqual(got, []int64{10, 11}) || n != 2 {
		t.Fatal(got, n)
	}
	if prefix(reflect.Value{}) != nil || prefix(reflect.ValueOf((func(func(int, int) bool))(nil))) != nil || prefix(reflect.ValueOf((*[2]int)(nil))) != nil {
		t.Fatal("invalid")
	}
}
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
