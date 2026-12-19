package main

import (
	"io"
	"strings"
	"testing"
)

func TestLimitReader(t *testing.T) {
	for _, tc := range []struct {
		limit int64
		want  string
		left  int
	}{
		{0, "", 4},
		{-1, "", 4},
		{2, "AB", 2},
		{4, "ABCD", 0},
		{8, "ABCD", 0},
	} {
		src := strings.NewReader("ABCD")
		data, err := io.ReadAll(io.LimitReader(src, tc.limit))
		if err != nil || string(data) != tc.want || src.Len() != tc.left {
			t.Errorf("limit=%d: got %q, %v; remaining=%d", tc.limit, data, err, src.Len())
		}
	}
}

func TestLimitedReaderRemaining(t *testing.T) {
	r := &io.LimitedReader{R: strings.NewReader("AB"), N: 4}
	data, err := io.ReadAll(r)
	if err != nil || string(data) != "AB" || r.N != 2 {
		t.Fatalf("got %q, %v; remaining=%d", data, err, r.N)
	}
}

func TestRejectOversizedInput(t *testing.T) {
	const limit = 4
	for _, input := range []string{"ABC", "ABCD", "ABCDE", "ABCDEFGH"} {
		data, err := io.ReadAll(io.LimitReader(strings.NewReader(input), limit+1))
		if err != nil || (len(data) > limit) != (len(input) > limit) {
			t.Fatalf("input %q: got %q, %v", input, data, err)
		}
	}
}
