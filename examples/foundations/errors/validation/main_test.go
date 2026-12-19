package main

import (
	"bytes"
	"errors"
	"testing"
)

func TestLoadPort(t *testing.T) {
	for _, port := range []int{1, 443, 65535} {
		if err := loadPort(port); err != nil {
			t.Fatalf("valid port %d: %v", port, err)
		}
	}
	for _, port := range []int{-1, 0, 65536} {
		err := loadPort(port)
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("port %d: category missing: %v", port, err)
		}
		field, ok := errors.AsType[*FieldError](err)
		if !ok || field == nil || field.Field != "port" {
			t.Fatalf("port %d: field missing: %v", port, err)
		}
	}
}

func TestReport(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"success", nil, ""},
		{"unrelated", errors.New("read failed"), "read failed\n"},
		{"category only", ErrInvalid, "invalid input\ncategory: invalid\n"},
		{"wrapped field", loadPort(0),
			"load config: port: invalid input\ncategory: invalid\nfield: port\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer
			if err := report(&b, tc.err); err != nil {
				t.Fatal(err)
			}
			if b.String() != tc.want {
				t.Fatalf("got %q, want %q", b.String(), tc.want)
			}
		})
	}
}
