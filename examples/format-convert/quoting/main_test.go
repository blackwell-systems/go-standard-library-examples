package main

import (
	"strconv"
	"testing"
	"unicode/utf8"
)

func TestBytes(t *testing.T) {
	raw := make([]byte, 256)
	for i := range raw {
		raw[i] = byte(i)
	}
	for _, q := range policies(string(raw)) {
		got, err := strconv.Unquote(q)
		if err != nil || got != string(raw) {
			t.Fatal(q, err)
		}
	}
	for _, tc := range []struct {
		append func([]byte, string) []byte
		quote  func(string) string
	}{
		{strconv.AppendQuote, strconv.Quote}, {strconv.AppendQuoteToASCII, strconv.QuoteToASCII}, {strconv.AppendQuoteToGraphic, strconv.QuoteToGraphic},
	} {
		if got := string(tc.append([]byte("x="), string(raw))); got != "x="+tc.quote(string(raw)) {
			t.Fatal(got)
		}
	}
}

func TestRunesAndGrammar(t *testing.T) {
	for _, tc := range []struct {
		append func([]byte, rune) []byte
		quote  func(rune) string
	}{
		{strconv.AppendQuoteRune, strconv.QuoteRune}, {strconv.AppendQuoteRuneToASCII, strconv.QuoteRuneToASCII}, {strconv.AppendQuoteRuneToGraphic, strconv.QuoteRuneToGraphic},
	} {
		for _, r := range []rune{'é', '\u00a0', -1} {
			if got := string(tc.append(nil, r)); got != tc.quote(r) {
				t.Fatal(got)
			}
		}
	}
	if got, err := strconv.Unquote(strconv.QuoteRune(-1)); err != nil || got != string(utf8.RuneError) {
		t.Fatal(got, err)
	}
	if !strconv.CanBackquote("a\tb") || strconv.CanBackquote("a\nb") || strconv.CanBackquote("a`b") {
		t.Fatal("raw literal eligibility")
	}
	if strconv.IsPrint('\u00a0') || !strconv.IsGraphic('\u00a0') {
		t.Fatal("graphic distinction")
	}
	r, multi, tail, err := strconv.UnquoteChar(`\xffrest`, '"')
	if err != nil || r != 255 || multi || tail != "rest" {
		t.Fatal(r, multi, tail, err)
	}
	q, tail, err := prefix(`"go" tail`)
	if err != nil || q != `"go"` || tail != " tail" {
		t.Fatal(q, tail, err)
	}
	if _, err := strconv.Unquote(`"go" tail`); err == nil {
		t.Fatal("accepted extra input")
	}
}
