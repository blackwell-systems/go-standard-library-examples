package main

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestIntegerBoundaries(t *testing.T) {
	got, err := asInteger("9007199254740993")
	if err != nil || got != 9007199254740993 {
		t.Fatal(got, err)
	}
	for _, s := range []string{"9223372036854775808", "1.5", "1e2"} {
		if _, err := asInteger(s); err == nil {
			t.Fatal(s)
		}
	}
	var typed int64
	if err := jsonv2.Unmarshal([]byte("9007199254740993"), &typed); err != nil ||
		typed != 9007199254740993 {
		t.Fatal(typed, err)
	}
	if err := jsonv2.Unmarshal([]byte("9223372036854775808"), &typed); err == nil {
		t.Fatal("accepted overflowing integer")
	}
}

func TestNumberTokens(t *testing.T) {
	n := jsontext.Int(9007199254740993)
	got, err := n.Int()
	if err != nil || got != 9007199254740993 {
		t.Fatal(got, err)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("wrong token kind did not panic")
		}
	}()
	_, _ = jsontext.String("7").Int()
}

func TestNumericTokenConversionErrors(t *testing.T) {
	for _, tc := range []struct {
		text string
		want int64
		err  error
	}{
		{"1.5", 1, strconv.ErrSyntax},
		{"1e2", 100, strconv.ErrSyntax},
		{"99999999999999999999", math.MaxInt64, strconv.ErrRange},
		{"-0", 0, nil},
	} {
		d := jsontext.NewDecoder(strings.NewReader(tc.text))
		tok, err := d.ReadToken()
		if err != nil || tok.Kind() != jsontext.KindNumber {
			t.Fatal(tc.text, tok, err)
		}
		got, err := tok.Int()
		if got != tc.want || !errors.Is(err, tc.err) {
			t.Fatal(tc.text, got, err)
		}
		if tc.text == "-0" {
			if got, err := tok.Uint(); got != 0 || !errors.Is(err, strconv.ErrSyntax) {
				t.Fatal(got, err)
			}
		}
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
