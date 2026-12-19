//go:build go1.24

package main

import (
	"crypto/subtle"
	"testing"
)

func TestDITCallback(t *testing.T) {
	done := make(chan int, 1)
	subtle.WithDataIndependentTiming(func() {
		subtle.WithDataIndependentTiming(func() {
			go func() { done <- subtle.ConstantTimeEq(7, 7) }()
		})
		if <-done != 1 {
			t.Error("callback result")
		}
	})
	// Functional control only, not a hardware timing test.
}
