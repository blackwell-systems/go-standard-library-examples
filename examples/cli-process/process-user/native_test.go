//go:build go1.26

package main

import (
	"errors"
	"os"
	"testing"
)

func TestHandleScope(t *testing.T) {
	p, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := p.Release(); err != nil {
			t.Error(err)
		}
	}()
	calls := 0
	err = p.WithHandle(func(handle uintptr) {
		// Observe callback scope only; do not retain or close the handle.
		calls++
	})
	if errors.Is(err, os.ErrNoHandle) {
		if calls != 0 {
			t.Fatal("callback invoked without a handle")
		}
		return
	}
	if err != nil || calls != 1 {
		t.Fatalf("callback count=%d err=%v", calls, err)
	}
}
