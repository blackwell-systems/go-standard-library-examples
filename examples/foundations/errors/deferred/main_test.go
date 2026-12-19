package main

import (
	"errors"
	"io"
	"os"
	"testing"
)

func TestNilInterfaceDefer(t *testing.T) {
	registered := false
	func() {
		defer func() {
			if recover() == nil {
				t.Error("expected panic while selecting method")
			}
		}()
		var rc io.ReadCloser
		defer rc.Close()
		registered = true
	}()
	if registered {
		t.Fatal("nil interface defer completed registration")
	}
}

func TestNilFileDefer(t *testing.T) {
	var file *os.File
	var got error
	registered := false
	func() {
		defer func() {
			if !registered {
				t.Error("deferred call ran before registration completed")
			}
		}()
		// Capture the method value now, as defer file.Close() would.
		closeFile := file.Close
		defer func() { got = closeFile() }()
		registered = true
	}()
	if !errors.Is(got, os.ErrInvalid) {
		t.Fatalf("Close returned %v, want os.ErrInvalid", got)
	}
}
