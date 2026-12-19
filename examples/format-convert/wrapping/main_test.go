package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestWrap(t *testing.T) {
	a, b := errors.New("a"), errors.New("b")
	e := fmt.Errorf("operation: %w; cleanup: %w", a, b)
	if !errors.Is(e, a) || !errors.Is(e, b) {
		t.Fatal(e)
	}
	u, ok := e.(interface{ Unwrap() []error })
	if !ok {
		t.Fatal("expected multiple children")
	}
	children := u.Unwrap()
	if len(children) != 2 || children[0] != a || children[1] != b {
		t.Fatal(children)
	}
	if errors.Is(fmt.Errorf("operation: %v", a), a) {
		t.Fatal("display unexpectedly wraps")
	}
}
