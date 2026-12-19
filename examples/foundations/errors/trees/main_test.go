package main

import (
	"errors"
	"fmt"
	"io/fs"
	"testing"
)

func TestTree(t *testing.T) {
	err := failures()
	var path *fs.PathError
	if !errors.As(err, &path) || path.Path != "input" {
		t.Fatalf("first match: %v", path)
	}
	if !errors.Is(err, fs.ErrPermission) || !errors.Is(err, fs.ErrInvalid) {
		t.Fatal("lost a child condition")
	}
	if errors.Unwrap(err) != nil || errors.Join(nil, nil) != nil {
		t.Fatal("unexpected unwrap or join result")
	}
	x := fmt.Errorf("both: %w / %w", fs.ErrPermission, fs.ErrInvalid)
	if !errors.Is(x, fs.ErrPermission) || !errors.Is(x, fs.ErrInvalid) {
		t.Fatal("multiple wrapping operands lost")
	}
	if got := errors.Join(nil, fs.ErrInvalid).Error(); got != fs.ErrInvalid.Error() {
		t.Fatalf("unexpected text %q", got)
	}
}
