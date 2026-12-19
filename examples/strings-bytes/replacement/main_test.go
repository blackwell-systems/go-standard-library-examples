package main

import (
	"errors"
	"strings"
	"testing"
)

func TestReplacement(t *testing.T) {
	dst := &limited{left: 2}
	n, err := strings.NewReplacer("ab", "XYZ").WriteString(dst, "ab")
	if n != 2 || !errors.Is(err, errFull) || string(dst.got) != "XY" {
		t.Fatal(n, err, string(dst.got))
	}
	if strings.ReplaceAll("éx", "", "|") != "|é|x|" ||
		strings.NewReplacer("", "|").Replace("é") == "|é|" ||
		strings.Join([]string{"a", "", "b"}, ",") != "a,,b" ||
		strings.Repeat("ab", 0) != "" {
		t.Fatal("construction boundary")
	}
}
