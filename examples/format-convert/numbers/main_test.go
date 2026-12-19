package main

import (
	"errors"
	"strconv"
	"testing"
)

func TestPorts(t *testing.T) {
	for _, tc := range []struct {
		text     string
		want     uint16
		category string
	}{
		{"1", 1, "ok"}, {"65535", 65535, "ok"},
		{"65536", 0, "range"}, {"0", 0, "other"},
		{"-1", 0, "syntax"}, {"+1", 0, "syntax"},
		{" 1", 0, "syntax"}, {"1_0", 0, "syntax"},
	} {
		got, err := parsePort(tc.text)
		if got != tc.want || category(err) != tc.category {
			t.Fatal(tc, got, err)
		}
	}
}

func category(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, strconv.ErrSyntax):
		return "syntax"
	case errors.Is(err, strconv.ErrRange):
		return "range"
	}
	return "other"
}
