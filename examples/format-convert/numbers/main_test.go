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
		if got != tc.want || classify(err) != tc.category {
			t.Fatal(tc, got, err)
		}
	}
}

func TestConversion(t *testing.T) {
	for _, tc := range []struct {
		text       string
		base, bits int
		want       int64
		category   string
	}{
		{"0x1_f", 0, 32, 31, "ok"}, {"010", 0, 32, 8, "ok"},
		{"010", 10, 32, 10, "ok"}, {"1_0", 10, 32, 0, "syntax"},
		{"128", 10, 8, 127, "range"}, {"-129", 10, 8, -128, "range"},
		{"1", 1, 32, 0, "other"}, {"1", 10, 65, 0, "other"},
	} {
		got, err := strconv.ParseInt(tc.text, tc.base, tc.bits)
		if got != tc.want || classify(err) != tc.category {
			t.Fatal(tc, got, err)
		}
		if err != nil {
			var num *strconv.NumError
			if !errors.As(err, &num) || num.Num != tc.text || num.Func != "ParseInt" || num.Unwrap() != num.Err {
				t.Fatal(err)
			}
		}
	}
	if strconv.Itoa(65) != "65" || strconv.FormatInt(-31, 16) != "-1f" || strconv.FormatUint(31, 16) != "1f" {
		t.Fatal("integer representations")
	}
	if got := string(strconv.AppendInt([]byte("x="), -31, 16)); got != "x=-1f" {
		t.Fatal(got)
	}
}

func TestBool(t *testing.T) {
	for _, s := range []string{"1", "t", "T", "TRUE", "true", "True"} {
		if b, err := strconv.ParseBool(s); err != nil || !b {
			t.Fatal(s, b, err)
		}
	}
	for _, s := range []string{"0", "f", "F", "FALSE", "false", "False"} {
		if b, err := strconv.ParseBool(s); err != nil || b {
			t.Fatal(s, b, err)
		}
	}
	for _, s := range []string{"yes", " true", "TrUe"} {
		if _, err := strconv.ParseBool(s); !errors.Is(err, strconv.ErrSyntax) {
			t.Fatal(s, err)
		}
	}
	if strconv.FormatBool(false) != "false" || string(appendFields([]byte("x "), 443, true)) != "x port=443 secure=true" {
		t.Fatal("boolean representation")
	}
}
