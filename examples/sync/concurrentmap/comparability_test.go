package main

import (
	"sync"
	"testing"
)

func TestIncomparableOldValue(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(*sync.Map)
	}{
		{"swap", func(m *sync.Map) {
			m.CompareAndSwap("key", []int{1}, []int{2})
		}},
		{"delete", func(m *sync.Map) {
			m.CompareAndDelete("key", []int{1})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m sync.Map
			m.Store("key", []int{1})
			defer func() {
				if recover() == nil {
					t.Error("expected incomparable old value panic")
				}
			}()
			tc.call(&m)
		})
	}
}
