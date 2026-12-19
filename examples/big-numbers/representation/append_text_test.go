package main

import (
	"bytes"
	"encoding"
	"math/big"
	"testing"
)

// TestAppendText127 compares AppendText, added in Go 1.24, with MarshalText.
func TestAppendText127(t *testing.T) {
	type textValue interface {
		encoding.TextAppender
		encoding.TextMarshaler
	}
	cases := []struct {
		v    textValue
		want string
	}{
		{big.NewInt(-256), "-256"},
		{big.NewRat(2, 1), "2"},
		{big.NewRat(-3, 4), "-3/4"},
		{new(big.Float).SetPrec(3).SetRat(big.NewRat(21, 16)), "1.2"},
	}
	for _, tc := range cases {
		for _, capacity := range []int{2, 128} {
			prefix := make([]byte, 2, capacity)
			copy(prefix, "v=")
			got, err := tc.v.AppendText(prefix)
			if err != nil || string(got) != "v="+tc.want || string(prefix) != "v=" {
				t.Fatal(tc.want, err, string(got))
			}
			marshaled, err := tc.v.MarshalText()
			if err != nil || !bytes.Equal(got[2:], marshaled) {
				t.Fatal(tc.want, err)
			}
		}
	}
}
